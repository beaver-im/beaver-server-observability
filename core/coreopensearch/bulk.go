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

package coreopensearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// BulkMaxDocs 单次 _bulk 的硬上限：客户端一次上报最多写这么多条，超了直接拒绝。
const BulkMaxDocs = 500

// BulkRaw 批量写入扁平 JSON 文档（_bulk NDJSON），返回实际成功条数。
// 部分失败不回滚已成功文档，但会把失败条数返回给调用方，由业务决定是否记日志。
func (c *Client) BulkRaw(ctx context.Context, index string, docs [][]byte) (int, error) {
	if c == nil || c.http == nil {
		return 0, fmt.Errorf("OpenSearch 未初始化")
	}
	if c.circuitOpen() {
		return 0, ErrCircuitOpen
	}
	index = strings.TrimSpace(index)
	if index == "" {
		return 0, fmt.Errorf("OpenSearch index 为空")
	}
	if len(docs) > BulkMaxDocs {
		return 0, fmt.Errorf("单次批量过大: %d > %d", len(docs), BulkMaxDocs)
	}

	var buf bytes.Buffer
	valid := 0
	for _, doc := range docs {
		if len(doc) == 0 {
			continue
		}
		doc = ensureAtTimestamp(doc)
		buf.WriteString(`{"index":{}}` + "\n")
		buf.Write(doc)
		buf.WriteString("\n")
		valid++
	}
	if valid == 0 {
		return 0, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/"+index+"/_bulk", bytes.NewReader(buf.Bytes()))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/x-ndjson")
	if c.username != "" {
		req.SetBasicAuth(c.username, c.password)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		c.recordFailure()
		return 0, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		c.recordFailure()
		return 0, fmt.Errorf("opensearch bulk failed: status=%d body=%s", resp.StatusCode, string(respBody))
	}

	var out struct {
		Errors bool `json:"errors"`
		Items  []map[string]struct {
			Status int `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(respBody, &out); err != nil {
		c.recordFailure()
		return 0, fmt.Errorf("opensearch bulk 响应解析失败: %w", err)
	}

	accepted := 0
	for _, item := range out.Items {
		for _, v := range item {
			if v.Status >= 200 && v.Status < 300 {
				accepted++
			}
		}
	}
	if accepted > 0 {
		c.failures.Store(0)
		c.openUntil.Store(0)
	}
	if out.Errors {
		return accepted, fmt.Errorf("opensearch bulk 部分失败: accepted=%d/%d", accepted, valid)
	}
	return accepted, nil
}
