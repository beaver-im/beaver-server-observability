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

import "strings"

// EtcdConf 是统一 etcd 客户端配置。
// 网关按 etcd 找 observability_api，本服务注册同一份 etcd，凭据必须一致。
// 字段名与 go-zero discov.EtcdConf 保持一致，便于同构配置。
type EtcdConf struct {
	Hosts []string
	Key   string `json:",optional"`
	User  string `json:",optional"`
	Pass  string `json:",optional"`
}

// Addrs 返回全部 etcd 地址，剔除空项后直接交给 clientv3.Config.Endpoints。
func (c EtcdConf) Addrs() []string {
	out := make([]string, 0, len(c.Hosts))
	for _, h := range c.Hosts {
		if h = strings.TrimSpace(h); h != "" {
			out = append(out, h)
		}
	}
	return out
}
// HTTPDiscoveryName 把 yaml 短名（如 account、open）变成 etcd HTTP 服务发现名（account_api、open_api）。
// 与 gateway ServiceAlias / 默认 {segment}_api 规则一致；勿把 URL 路径段直接当作注册名。
func HTTPDiscoveryName(shortName string) string {
	return strings.TrimSpace(shortName) + "_api"
}
