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

package main

import (
	"flag"
	"fmt"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"

	"github.com/beaver-im/beaver-server-observability/app/observability/observability_api/internal/config"
	"github.com/beaver-im/beaver-server-observability/app/observability/observability_api/internal/handler"
	"github.com/beaver-im/beaver-server-observability/app/observability/observability_api/internal/svc"
	"github.com/beaver-im/beaver-server-observability/commonconfig"
	"github.com/beaver-im/beaver-server-observability/common/etcd"
	httpMiddleware "github.com/beaver-im/beaver-server-observability/common/middleware/http"
	"github.com/beaver-im/beaver-server-observability/utils/beaverlog"
)

var configFile = flag.String("f", "etc/observability.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	beaverlog.InitFromConf(c.RestConf.ServiceConf)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	server.Use(httpMiddleware.TraceMiddleware)

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	// 注册 etcd 只为北向服务发现：客户端日志上报经 gateway 转发到 observability_api。
	// 东西向机器面（beaver-backend 查日志）仍按 RemoteProxy 内网地址直连，不经网关。
	etcd.DeliveryAddress(c.Etcd.Addrs(), c.Etcd.User, c.Etcd.Pass, commonconfig.HTTPDiscoveryName(c.Name), fmt.Sprintf("%s:%d", c.Host, c.Port))

	fmt.Printf("Starting observability_api at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
