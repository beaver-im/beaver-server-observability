/*
 * Copyright (c) 2024-2026 Beaver IM Team
 * SPDX-License-Identifier: MIT
 * Project: beaver-server-observability
 * https://github.com/wsrh8888/beaver-server
 *
 * 中文：
 * 本文件为海狸 IM（Beaver IM）开源项目源代码。
 * 版权所有 © 2024-2026 Beaver IM Team，基于 MIT 协议授权。
 * 禁止删除、篡改或替换本文件头部版权与许可声明。
 * 使用与商业授权说明：https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * English:
 * This file is part of the Beaver IM open-source project.
 * Copyright (c) 2024-2026 Beaver IM Team. Licensed under the MIT License.
 * Do not remove, alter, or replace this copyright and license header.
 * Usage & commercial licensing: https://wsrh8888.github.io/beaver-docs/community/license.html
 *
 * beaver-server-header-v1
 */

package middleware

import (
	"net/http"
	"strings"

	"github.com/zeromicro/go-zero/rest"

	"github.com/wsrh8888/beaver-server-observability/app/observability/observability_api/internal/config"
	"github.com/wsrh8888/beaver-server-observability/utils/s2s"
)

const bearerPrefix = "Bearer "

// NewJwtS2s 机器面入站闸门：只认本仓签发的 HS256 机器票（observability:internal）。
// 本仓只有机器面，所有业务路由都必须挂它。
func NewJwtS2s(c config.Config) rest.Middleware {
	secret := c.S2S.Secret
	clients := make(map[string]s2s.ClientEntry, len(c.S2S.Clients))
	for id, entry := range c.S2S.Clients {
		clients[id] = s2s.ClientEntry{ClientSecret: entry.ClientSecret}
	}
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			raw := strings.TrimSpace(r.Header.Get("Authorization"))
			if !strings.HasPrefix(raw, bearerPrefix) {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			clientID, err := s2s.Verify(secret, strings.TrimSpace(strings.TrimPrefix(raw, bearerPrefix)))
			if err != nil {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			// 注册表里没有这个 client 也拒绝：票合法但调用方已下线。
			entry, ok := clients[clientID]
			if !ok || entry.ClientSecret == "" || secret == "" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			r.Header.Del(s2s.HeaderClientID)
			r.Header.Set(s2s.HeaderClientID, clientID)
			next(w, r.WithContext(s2s.WithPrincipal(r.Context(), clientID)))
		}
	}
}
