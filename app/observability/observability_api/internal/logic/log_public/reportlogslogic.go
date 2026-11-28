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
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/wsrh8888/beaver-server-observability/app/observability/observability_api/internal/svc"
	"github.com/wsrh8888/beaver-server-observability/app/observability/observability_api/internal/types"
	"github.com/wsrh8888/beaver-server-observability/core/coreopensearch"

	beaverlog "github.com/wsrh8888/beaver-server-observability/utils/beaverlog"
	"github.com/wsrh8888/beaver-server-observability/utils/beaverlog/model"
)

// clientLogIndexDefault 与服务端日志共用的唯一索引。
const clientLogIndexDefault = "beaver-logs"

// clientLogFields 客户端日志允许落库的字段白名单。
// 公开面必须收敛字段：否则任意客户端塞随机键会在 OpenSearch 里撑出成千上万个 mapping 字段。
// source 在白名单里且采用客户端自报值——服务端日志由 Vector 打 source=server，不经过本接口，
// 所以客户端报什么就存什么（desktop=main|render、flutter=flutter），服务端只做小写归一。
var clientLogFields = map[string]struct{}{
	"level":        {},
	"message":      {},
	"module":       {},
	"source":       {},
	"user_id":      {},
	"device_id":    {},
	"platform":     {},
	"project_name": {},
	"version":      {},
	"timestamp":    {},
}

// clientLogSourceFallback 客户端没报 source 时的兜底值。
const clientLogSourceFallback = "client"

// maxSourceLen source 长度上限，防止客户端塞长串污染聚合维度。
const maxSourceLen = 32

type ReportLogsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logger *beaverlog.Logger
}

// 客户端日志上报
func NewReportLogsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReportLogsLogic {
	return &ReportLogsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		logger: beaverlog.New("ReportLogs", ctx),
	}
}

// ReportLogs 客户端日志批量落库到 beaver-logs，source 用客户端上报值。
// 单条脏数据只丢弃自己，不拖垮整批；部分失败按已写入条数返回，客户端不重试。
func (l *ReportLogsLogic) ReportLogs(req *types.ReportLogsReq) (*types.ReportLogsRes, error) {
	if l.svcCtx.OpenSearch == nil {
		return nil, fmt.Errorf("OpenSearch 未配置")
	}
	if len(req.Logs) == 0 {
		return &types.ReportLogsRes{Accepted: 0}, nil
	}
	if len(req.Logs) > coreopensearch.BulkMaxDocs {
		return nil, fmt.Errorf("单次上报过大: %d > %d", len(req.Logs), coreopensearch.BulkMaxDocs)
	}

	bodies := make([][]byte, 0, len(req.Logs))
	for _, item := range req.Logs {
		doc := sanitizeClientLog(item)
		if len(doc) == 0 {
			continue
		}
		body, err := json.Marshal(doc)
		if err != nil {
			continue
		}
		bodies = append(bodies, body)
	}
	if len(bodies) == 0 {
		return &types.ReportLogsRes{Accepted: 0}, nil
	}

	index := l.svcCtx.Config.OpenSearch.LogIndex
	if index == "" {
		index = clientLogIndexDefault
	}
	ctx, cancel := context.WithTimeout(l.ctx, 5*time.Second)
	defer cancel()

	accepted, err := l.svcCtx.OpenSearch.BulkRaw(ctx, index, bodies)
	if err != nil {
		l.logger.Error(model.LogMsg{
			Text: "客户端日志写入失败",
			Data: map[string]interface{}{
				"index":    index,
				"accepted": accepted,
				"total":    len(bodies),
				"err":      err.Error(),
			},
		})
		if accepted == 0 {
			return nil, err
		}
	}
	return &types.ReportLogsRes{Accepted: accepted}, nil
}

// sanitizeClientLog 按白名单裁剪字段、level 与 source 统一小写。
// source 用客户端上报值，缺失时兜底 "client"；没有 message 的条目视为脏数据直接丢弃。
func sanitizeClientLog(item map[string]interface{}) map[string]any {
	if len(item) == 0 {
		return nil
	}
	doc := make(map[string]any, len(clientLogFields)+1)
	for k, v := range item {
		key := strings.ToLower(strings.TrimSpace(k))
		if _, ok := clientLogFields[key]; !ok {
			continue
		}
		doc[key] = v
	}
	message, _ := doc["message"].(string)
	if strings.TrimSpace(message) == "" {
		return nil
	}
	if level, ok := doc["level"].(string); ok {
		doc["level"] = strings.ToLower(level)
	} else {
		doc["level"] = "info"
	}
	doc["source"] = normalizeSource(doc["source"])
	return doc
}

// normalizeSource 采用客户端自报的来源（main/render/flutter…），只做小写与长度收敛。
func normalizeSource(v any) string {
	s, _ := v.(string)
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return clientLogSourceFallback
	}
	if len(s) > maxSourceLen {
		s = s[:maxSourceLen]
	}
	return s
}
