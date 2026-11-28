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

package logic

import (
	"context"
	"errors"
	"time"

	"github.com/wsrh8888/beaver-server-observability/app/observability/observability_api/internal/svc"
	"github.com/wsrh8888/beaver-server-observability/app/observability/observability_api/internal/types"
	"github.com/wsrh8888/beaver-server-observability/utils/s2s"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "github.com/wsrh8888/beaver-server-observability/utils/beaverlog"
)

type MachineTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewMachineTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MachineTokenLogic {
	return &MachineTokenLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("MachineToken", ctx),
	}
}

// MachineToken 校验调用方凭据后签发受众 observability:internal 的机器票。
func (l *MachineTokenLogic) MachineToken(req *types.MachineTokenReq) (*types.MachineTokenRes, error) {
	cfg := l.svcCtx.Config.S2S
	clients := make(map[string]s2s.ClientEntry, len(cfg.Clients))
	for id, entry := range cfg.Clients {
		clients[id] = s2s.ClientEntry{ClientSecret: entry.ClientSecret}
	}
	if len(clients) == 0 || cfg.Secret == "" {
		return nil, errors.New("S2S 未配置")
	}
	if !s2s.AuthenticateClient(clients, req.ClientId, req.ClientSecret) {
		logx.WithContext(l.ctx).Errorf("机器票签发被拒: clientId=%s", req.ClientId)
		return nil, errors.New("invalid_client")
	}
	token, err := s2s.Issue(cfg.Secret, l.svcCtx.Config.Name, req.ClientId, s2s.S2STTL)
	if err != nil {
		return nil, err
	}
	return &types.MachineTokenRes{
		AccessToken: token,
		TokenType:   "Bearer",
		ExpiresIn:   int64(s2s.S2STTL / time.Second),
	}, nil
}
