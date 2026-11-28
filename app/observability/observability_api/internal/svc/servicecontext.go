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

package svc

import (
	"github.com/zeromicro/go-zero/rest"

	"github.com/wsrh8888/beaver-server-observability/app/observability/observability_api/internal/config"
	"github.com/wsrh8888/beaver-server-observability/app/observability/observability_api/internal/middleware"
	"github.com/wsrh8888/beaver-server-observability/core/coreopensearch"
)

// ServiceContext 只持有 OpenSearch 出口与机器面闸门，无 DB/RPC/MQ。
type ServiceContext struct {
	Config     config.Config
	OpenSearch *coreopensearch.Client
	JwtS2s     rest.Middleware
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:     c,
		OpenSearch: coreopensearch.New(c.OpenSearch.Addr, c.OpenSearch.Username, c.OpenSearch.Password),
		JwtS2s:     middleware.NewJwtS2s(c),
	}
}
