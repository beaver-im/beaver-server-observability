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

package commonconfig

import (
	"net"
	"os"
	"strings"

	"github.com/zeromicro/go-zero/core/netx"
)

// PodIP 返回环境变量 POD_IP（compose / K8s 注入的可达广播地址）。
func PodIP() string {
	return strings.TrimSpace(os.Getenv("POD_IP"))
}

// ResolveAdvertiseIP 决定注册到 etcd 的 IP。
// 有 POD_IP 则用 POD_IP；否则用非 0.0.0.0 的监听 host；再否则探测本机网卡（本地开发）。
func ResolveAdvertiseIP(listenHost string) string {
	if ip := PodIP(); ip != "" {
		return ip
	}
	if listenHost != "" && listenHost != "0.0.0.0" {
		return listenHost
	}
	return netx.InternalIp()
}

// EnsureRPCListenOn：go-zero zrpc 仅在 ListenOn host 为 0.0.0.0 时才会用 POD_IP 注册 etcd。
// 若已设置 POD_IP 而 yaml 里写死了其它 host，把 host 改为 0.0.0.0，监听仍覆盖所有网卡。
func EnsureRPCListenOn(listenOn string) string {
	if PodIP() == "" {
		return listenOn
	}
	host, port, err := net.SplitHostPort(listenOn)
	if err != nil {
		return listenOn
	}
	if host == "0.0.0.0" || host == "" {
		return listenOn
	}
	return net.JoinHostPort("0.0.0.0", port)
}