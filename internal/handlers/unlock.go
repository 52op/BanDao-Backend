package handlers

import (
	"net/http"
	"time"

	"bandao-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// VerifyUnlockCode 验证解锁码（公开 API，无需登录）
func (h *Handler) VerifyUnlockCode(c *gin.Context) {
	var req struct {
		Code string `json:"code"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	if req.Code == "" {
		utils.Fail(c, http.StatusBadRequest, "解锁码不能为空")
		return
	}

	// 查找未使用的解锁码
	var codeID int
	err := h.DB.QueryRow(
		"SELECT id FROM unlock_codes WHERE code = ? AND used = 0",
		req.Code,
	).Scan(&codeID)
	if err != nil {
		utils.Fail(c, http.StatusNotFound, "无效的解锁码")
		return
	}

	// 标记为已使用（匿名使用，不绑定用户）
	_, err = h.DB.Exec(
		"UPDATE unlock_codes SET used = 1, used_at = datetime('now') WHERE id = ?",
		codeID,
	)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "验证解锁码失败")
		return
	}

	utils.OK(c, gin.H{"valid": true})
}

// AdminCreateUnlockCode 管理接口：生成解锁码
func (h *Handler) AdminCreateUnlockCode(c *gin.Context) {
	var req struct {
		Count int `json:"count"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		req.Count = 1
	}
	if req.Count <= 0 || req.Count > 100 {
		req.Count = 1
	}

	type CodeItem struct {
		Code string `json:"code"`
	}

	var codes []CodeItem
	for i := 0; i < req.Count; i++ {
		code := generateCode()
		_, err := h.DB.Exec(
			"INSERT INTO unlock_codes (code) VALUES (?)",
			code,
		)
		if err != nil {
			continue
		}
		codes = append(codes, CodeItem{Code: code})
	}

	utils.OK(c, codes)
}

// AdminListUnlockCodes 管理接口：解锁码列表
func (h *Handler) AdminListUnlockCodes(c *gin.Context) {
	rows, err := h.DB.Query(`
		SELECT id, code, used, used_by, created_at, used_at
		FROM unlock_codes
		ORDER BY created_at DESC
		LIMIT 200
	`)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询解锁码失败")
		return
	}
	defer rows.Close()

	type CodeItem struct {
		ID        int     `json:"id"`
		Code      string  `json:"code"`
		Used      bool    `json:"used"`
		UsedBy    *int    `json:"used_by"`
		CreatedAt string  `json:"created_at"`
		UsedAt    *string `json:"used_at"`
	}

	var codes []CodeItem
	for rows.Next() {
		var item CodeItem
		var used int
		if err := rows.Scan(&item.ID, &item.Code, &used, &item.UsedBy, &item.CreatedAt, &item.UsedAt); err != nil {
			continue
		}
		item.Used = used == 1
		codes = append(codes, item)
	}

	if codes == nil {
		codes = []CodeItem{}
	}
	utils.OK(c, codes)
}

func generateCode() string {
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	now := time.Now().UnixNano()
	code := make([]byte, 8)
	for i := range code {
		code[i] = chars[now%int64(len(chars))]
		now /= int64(len(chars))
	}
	return string(code)
}
