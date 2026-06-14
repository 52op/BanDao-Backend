package handlers

import (
	"net/http"

	"bandao-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// TrackUsage 记录工具使用（公开 API，限流）
func (h *Handler) TrackUsage(c *gin.Context) {
	var req struct {
		ToolSlug   string `json:"tool_slug"`
		Status     string `json:"status"`
		DurationMs int    `json:"duration_ms"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	if req.ToolSlug == "" {
		utils.Fail(c, http.StatusBadRequest, "tool_slug 不能为空")
		return
	}
	if req.Status == "" {
		req.Status = "success"
	}

	// 简单 IP 哈希（不存储明文 IP）
	ip := c.ClientIP()
	ipHash := simpleHash(ip)

	_, err := h.DB.Exec(
		`INSERT INTO usage_stats (tool_slug, ip_hash, status, duration_ms) VALUES (?, ?, ?, ?)`,
		req.ToolSlug, ipHash, req.Status, req.DurationMs,
	)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "记录使用统计失败")
		return
	}

	utils.OK(c, nil)
}

// AdminGetStats 管理接口：使用统计概览
func (h *Handler) AdminGetStats(c *gin.Context) {
	// 总使用次数
	var totalCount int
	h.DB.QueryRow("SELECT COUNT(*) FROM usage_stats").Scan(&totalCount)

	// 今日使用次数
	var todayCount int
	h.DB.QueryRow("SELECT COUNT(*) FROM usage_stats WHERE date(created_at) = date('now')").Scan(&todayCount)

	// 工具使用排行
	type ToolStat struct {
		ToolSlug string `json:"tool_slug"`
		Count    int    `json:"count"`
	}
	rows, err := h.DB.Query(`
		SELECT tool_slug, COUNT(*) as cnt
		FROM usage_stats
		GROUP BY tool_slug
		ORDER BY cnt DESC
		LIMIT 20
	`)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询统计失败")
		return
	}
	defer rows.Close()

	var toolStats []ToolStat
	for rows.Next() {
		var s ToolStat
		if err := rows.Scan(&s.ToolSlug, &s.Count); err != nil {
			continue
		}
		toolStats = append(toolStats, s)
	}

	// 用户数
	var userCount int
	h.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&userCount)

	// 工具数
	var toolCount int
	h.DB.QueryRow("SELECT COUNT(*) FROM tools").Scan(&toolCount)

	utils.OK(c, gin.H{
		"total_count": totalCount,
		"today_count": todayCount,
		"tool_stats":  toolStats,
		"user_count":  userCount,
		"tool_count":  toolCount,
	})
}

func simpleHash(s string) string {
	// 简单的哈希用于 IP 匿名化
	h := 0
	for _, c := range s {
		h = h*31 + int(c)
	}
	if h < 0 {
		h = -h
	}
	return string(rune(h%26 + 'a'))
}
