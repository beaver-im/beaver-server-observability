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

// Package logsearch 是服务端日志与客户端日志共用的检索底座：
// 只负责「把查询条件翻译成 OpenSearch DSL」和「把 _search 响应摊平成 Hit」，
// 不决定查哪个索引、也不决定返回哪个契约的字段——那是各业务 logic 的事。
package logsearch

import (
	"encoding/json"
	"fmt"
	"time"
)

// Query 一次日志检索的条件。Fields 是关键词检索命中的字段集。
type Query struct {
	Source    string
	Level     string
	Keyword   string
	Fields    []string
	StartTime int64
	EndTime   int64
	Page      int32
	PageSize  int32
}

// maxPageSize 单页硬上限，防止一次拉爆内存与响应体。
const maxPageSize = 200

// BuildDSL 生成 _search 请求体：level 精确匹配 + 关键词模糊匹配 + @timestamp 区间，按时间倒序。
func BuildDSL(q Query) ([]byte, error) {
	page, pageSize := int(q.Page), int(q.PageSize)
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}

	must := make([]map[string]any, 0, 4)
	if q.Source != "" {
		must = append(must, map[string]any{"term": map[string]any{"source": q.Source}})
	}
	if q.Level != "" {
		must = append(must, map[string]any{"term": map[string]any{"level": q.Level}})
	}
	if q.Keyword != "" {
		must = append(must, map[string]any{"query_string": map[string]any{
			"query":            "*" + q.Keyword + "*",
			"fields":           q.Fields,
			"analyze_wildcard": true,
		}})
	}
	timeRange := map[string]any{}
	if q.StartTime > 0 {
		timeRange["gte"] = time.UnixMilli(q.StartTime).UTC().Format(time.RFC3339)
	}
	if q.EndTime > 0 {
		timeRange["lte"] = time.UnixMilli(q.EndTime).UTC().Format(time.RFC3339)
	}
	if len(timeRange) > 0 {
		must = append(must, map[string]any{"range": map[string]any{"@timestamp": timeRange}})
	}

	query := map[string]any{"match_all": map[string]any{}}
	if len(must) > 0 {
		query = map[string]any{"bool": map[string]any{"must": must}}
	}

	dsl := map[string]any{
		"from":  (page - 1) * pageSize,
		"size":  pageSize,
		"sort":  []any{map[string]any{"@timestamp": map[string]any{"order": "desc"}}},
		"query": query,
	}
	return json.Marshal(dsl)
}

// Hit 一条日志文档摊平后的字段。服务端与客户端同桶，各自没写的字段为空。
type Hit struct {
	Level       string
	Content     string
	Message     string
	Source      string
	Module      string
	Scene       string
	Caller      string
	TraceID     string
	UserID      string
	DeviceID    string
	Platform    string
	ProjectName string
	Version     string
	AtTime      string
	Timestamp   int64
}

// ParseHits 解析 _search 响应。timestamp 兼容数字与 RFC3339 字符串。
func ParseHits(raw []byte) (int64, []Hit, error) {
	var es struct {
		Hits struct {
			Total struct {
				Value int64 `json:"value"`
			} `json:"total"`
			Hits []struct {
				Source struct {
					Level       string `json:"level"`
					Content     string `json:"content"`
					Message     string `json:"message"`
					Source      string `json:"source"`
					Module      string `json:"module"`
					Scene       string `json:"scene"`
					Caller      string `json:"caller"`
					TraceID     string `json:"traceId"`
					UserID      string `json:"user_id"`
					DeviceID    string `json:"device_id"`
					Platform    string `json:"platform"`
					ProjectName string `json:"project_name"`
					Version     string `json:"version"`
					AtTime      string `json:"@timestamp"`
					Timestamp   any    `json:"timestamp"`
				} `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	if err := json.Unmarshal(raw, &es); err != nil {
		return 0, nil, fmt.Errorf("解析 OpenSearch 响应失败: %w", err)
	}
	hits := make([]Hit, 0, len(es.Hits.Hits))
	for _, h := range es.Hits.Hits {
		hits = append(hits, Hit{
			Level:       h.Source.Level,
			Content:     h.Source.Content,
			Message:     h.Source.Message,
			Source:      h.Source.Source,
			Module:      h.Source.Module,
			Scene:       h.Source.Scene,
			Caller:      h.Source.Caller,
			TraceID:     h.Source.TraceID,
			UserID:      h.Source.UserID,
			DeviceID:    h.Source.DeviceID,
			Platform:    h.Source.Platform,
			ProjectName: h.Source.ProjectName,
			Version:     h.Source.Version,
			AtTime:      h.Source.AtTime,
			Timestamp:   millis(h.Source.Timestamp),
		})
	}
	return es.Hits.Total.Value, hits, nil
}

// millis 兼容 Vector 透传的数字时间戳与字符串时间戳；拿不到时返回 0。
func millis(v any) int64 {
	switch t := v.(type) {
	case float64:
		return int64(t)
	case string:
		if parsed, err := time.Parse(time.RFC3339Nano, t); err == nil {
			return parsed.UnixMilli()
		}
	}
	return 0
}
