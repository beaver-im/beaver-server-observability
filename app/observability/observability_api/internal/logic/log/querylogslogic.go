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
	"fmt"
	"strings"
	"time"

	"github.com/wsrh8888/beaver-server-observability/app/observability/observability_api/internal/logsearch"
	"github.com/wsrh8888/beaver-server-observability/app/observability/observability_api/internal/svc"
	"github.com/wsrh8888/beaver-server-observability/app/observability/observability_api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"

	beaverlog "github.com/wsrh8888/beaver-server-observability/utils/beaverlog"
)

// logIndexDefault 唯一的日志索引：服务端与客户端同桶。
const logIndexDefault = "beaver-logs"

// logKeywordFields 关键词检索字段（两类日志的字段并集）。
var logKeywordFields = []string{"message", "content", "module", "scene", "caller", "traceId"}

// 常用 source 取值，仅作注释性常量；过滤不枚举白名单，见 normalizeSource。
const (
	sourceServer = "server" // 服务端日志：Vector 采集时打标
	sourceClient = "client" // 客户端日志：上报未带 source 时的兜底
)

// maxSourceLen source 长度上限，与上报侧白名单保持一致。
const maxSourceLen = 32

type QueryLogsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

func NewQueryLogsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryLogsLogic {
	return &QueryLogsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("QueryLogs", ctx),
	}
}

// QueryLogs 查 beaver-logs 单索引，source 只做可选精确过滤（空=全部来源）。
func (l *QueryLogsLogic) QueryLogs(req *types.QueryLogsReq) (*types.QueryLogsRes, error) {
	if l.svcCtx.OpenSearch == nil {
		return nil, fmt.Errorf("OpenSearch 未配置")
	}
	source, err := normalizeSource(req.Source)
	if err != nil {
		return nil, err
	}

	dsl, err := logsearch.BuildDSL(logsearch.Query{
		Source:    source,
		Level:     strings.ToLower(req.Level),
		Keyword:   req.Keyword,
		Fields:    logKeywordFields,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
		Page:      req.Page,
		PageSize:  req.PageSize,
	})
	if err != nil {
		return nil, err
	}

	index := l.svcCtx.Config.OpenSearch.LogIndex
	if index == "" {
		index = logIndexDefault
	}
	ctx, cancel := context.WithTimeout(l.ctx, 5*time.Second)
	defer cancel()

	raw, err := l.svcCtx.OpenSearch.SearchRaw(ctx, index, dsl)
	if err != nil {
		logx.WithContext(l.ctx).Errorf("查询日志失败 index=%s source=%s: %v", index, source, err)
		return nil, err
	}

	total, hits, err := logsearch.ParseHits(raw)
	if err != nil {
		return nil, err
	}
	items := make([]types.QueryLogsItem, 0, len(hits))
	for _, h := range hits {
		message := h.Message
		if message == "" {
			message = h.Content // Vector 采集的字段是 content
		}
		items = append(items, types.QueryLogsItem{
			Level:       h.Level,
			Message:     message,
			Source:      h.Source,
			Module:      h.Module,
			Scene:       h.Scene,
			Caller:      h.Caller,
			TraceID:     h.TraceID,
			UserID:      h.UserID,
			DeviceID:    h.DeviceID,
			Platform:    h.Platform,
			ProjectName: h.ProjectName,
			Version:     h.Version,
			Timestamp:   h.Timestamp,
			CreatedAt:   h.AtTime,
		})
	}
	return &types.QueryLogsRes{Total: total, Logs: items}, nil
}

// normalizeSource 归一 source 过滤条件：空=不过滤，其余按上报值原样做精确匹配。
// 不枚举白名单——来源是客户端/采集侧自报的（server、main、render、flutter…），
// 新增端不该要求改服务端；只做小写与长度收敛，防长串污染聚合维度。
func normalizeSource(v string) (string, error) {
	s := strings.ToLower(strings.TrimSpace(v))
	if s == "" {
		return "", nil
	}
	if len(s) > maxSourceLen {
		s = s[:maxSourceLen]
	}
	return s, nil
}
