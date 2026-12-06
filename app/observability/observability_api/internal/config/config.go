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

package config

import (
	"github.com/beaver-im/beaver-server-observability/commonconfig"
	"github.com/zeromicro/go-zero/rest"
)

// Config 可观测性服务：日志写入 + 日志检索，不含统计/埋点/MQ。
type Config struct {
	rest.RestConf
	// Etcd 仅用于北向服务发现：客户端日志上报经 gateway 转发，网关按 etcd 找 observability_api。
	// 东西向机器面（beaver-backend 查日志）仍按 RemoteProxy 内网地址直连，不经网关。
	Etcd commonconfig.EtcdConf `json:",optional"`
	// AdvertiseHost 是注册到 etcd 的广播地址；留空时读 POD_IP，再退回监听 host。
	AdvertiseHost string `json:",optional"`
	// S2S 机器面：Secret 验入站票，Clients 是允许换票的调用方注册表（fail-closed）。
	S2S struct {
		Secret  string
		Clients map[string]struct {
			ClientSecret string
		}
	} `json:",optional"`
	OpenSearch struct {
		Addr     string
		Username string `json:",optional"`
		Password string `json:",optional"`
		// LogIndex 唯一的日志索引：服务端（Vector 采集）与客户端（SDK 上报）同桶，
		// 靠文档里的 source 字段区分，便于按 traceId / user_id 串联两端。
		LogIndex string `json:",default=beaver-logs"`
	}
}
