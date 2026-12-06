/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server-observability
 * https://github.com/beaver-im/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://beaver-im.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://beaver-im.github.io/beaver-docs/community/license.html
 */

package etcd

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/netx"
	clientv3 "go.etcd.io/etcd/client/v3"
)

// GetServiceAddr 按服务名从 etcd 取一个实例地址。
func GetServiceAddr(etcdAddrs []string, user, pass, serviceName string) string {
	client, err := initEtcd(etcdAddrs, user, pass)
	if err != nil {
		logx.Errorf("初始化etcd客户端失败: %v", err)
		return ""
	}
	defer client.Close()

	keyPrefix := fmt.Sprintf("/services/%s", serviceName)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := client.Get(ctx, keyPrefix, clientv3.WithPrefix())
	if err != nil {
		logx.Errorf("获取etcd地址失败: %v", err)
		return ""
	}
	if len(resp.Kvs) == 0 {
		logx.Errorf("获取etcd地址失败，没有找到服务: %s", serviceName)
		return ""
	}

	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	selectedInstance := resp.Kvs[r.Intn(len(resp.Kvs))]
	return string(selectedInstance.Value)
}

// initEtcd 建客户端。etcd 开了 auth 后必须带凭据，否则注册/发现都会失败。
func initEtcd(etcdAddrs []string, user, pass string) (*clientv3.Client, error) {
	cfg := clientv3.Config{
		Endpoints:   etcdAddrs,
		DialTimeout: 5 * time.Second,
	}
	if user != "" {
		cfg.Username = user
		cfg.Password = pass
	}
	return clientv3.New(cfg)
}

// DeliveryAddress 注册服务地址到 etcd，并设置租约。
// ResolveAdvertiseIP 决定注册到 etcd 的 IP。
// 优先级：显式 AdvertiseHost > 已配置的监听 host > POD_IP > 网卡探测。
// 监听仍可保持 0.0.0.0，注册地址则由 POD_IP / AdvertiseHost 显式给出。
func ResolveAdvertiseIP(host, advertiseHost string) string {
	if advertiseHost != "" {
		return advertiseHost
	}
	if host != "" && host != "0.0.0.0" {
		return host
	}
	if ip := os.Getenv("POD_IP"); ip != "" {
		return ip
	}
	return netx.InternalIp()
}

func DeliveryAddress(etcdAddrs []string, user, pass, serviceName, addr, advertiseHost string) {
	list := strings.Split(addr, ":")
	if len(list) != 2 {
		logx.Error("addr格式错误")
		return
	}
	ip := ResolveAdvertiseIP(list[0], advertiseHost)
	addr = ip + ":" + list[1]

	client, err := initEtcd(etcdAddrs, user, pass)
	if err != nil {
		logx.Error("初始化etcd客户端失败", err)
		return
	}
	// client 生命周期与进程一致：KeepAlive 依赖它持续续约，不能在这里 Close。
	// 断线重连由 keepAliveService -> reconnectEtcd 负责。

	if err := registerServiceWithRetry(client, etcdAddrs, user, pass, serviceName, addr); err != nil {
		logx.Error("服务注册失败", err)
	}
}

func registerServiceWithRetry(client *clientv3.Client, etcdAddrs []string, user, pass, serviceName, addr string) error {
	for {
		err := registerService(client, etcdAddrs, user, pass, serviceName, addr)
		if err == nil {
			return nil
		}
		logx.Error("注册服务失败，重试中...", err)
		time.Sleep(2 * time.Second)
	}
}

func registerService(client *clientv3.Client, etcdAddrs []string, user, pass, serviceName, addr string) error {
	resp, err := client.Grant(context.Background(), 10)
	if err != nil {
		return fmt.Errorf("创建租约失败: %w", err)
	}

	key := fmt.Sprintf("/services/%s/%s", serviceName, addr)
	if _, err = client.Put(context.Background(), key, addr, clientv3.WithLease(resp.ID)); err != nil {
		return fmt.Errorf("上送etcd地址失败: %w", err)
	}
	logx.Info("上送etcd地址成功", addr)

	ch, kaerr := client.KeepAlive(context.Background(), resp.ID)
	if kaerr != nil {
		return fmt.Errorf("设置租约续约失败: %w", kaerr)
	}

	go keepAliveService(client, etcdAddrs, user, pass, serviceName, addr, ch)
	return nil
}

func keepAliveService(client *clientv3.Client, etcdAddrs []string, user, pass, serviceName, addr string, ch <-chan *clientv3.LeaseKeepAliveResponse) {
	for {
		select {
		case ka, ok := <-ch:
			if !ok {
				logx.Error("续约频道关闭")
				reconnectEtcd(client, etcdAddrs, user, pass, serviceName, addr)
				return
			}
			if ka == nil {
				logx.Error("租约失效")
				reconnectEtcd(client, etcdAddrs, user, pass, serviceName, addr)
				return
			}
		}
	}
}

func reconnectEtcd(client *clientv3.Client, etcdAddrs []string, user, pass, serviceName, addr string) {
	logx.Info("尝试重新连接etcd并注册服务")
	client.Close()

	for {
		newClient, err := initEtcd(etcdAddrs, user, pass)
		if err == nil {
			client = newClient
			break
		}
		logx.Error("重新初始化etcd客户端失败", err)
		time.Sleep(2 * time.Second)
	}

	registerServiceWithRetry(client, etcdAddrs, user, pass, serviceName, addr)
}
