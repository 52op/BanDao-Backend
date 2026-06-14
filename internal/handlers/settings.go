package handlers

import (
	"net/http"

	"bandao-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// GetSettings 返回公开站点设置（公开 API）
func (h *Handler) GetSettings(c *gin.Context) {
	rows, err := h.DB.Query("SELECT key, value FROM site_settings")
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询设置失败")
		return
	}
	defer rows.Close()

	settings := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			continue
		}
		settings[k] = v
	}

	utils.OK(c, settings)
}

// AdminGetSettings 管理接口：获取所有设置
func (h *Handler) AdminGetSettings(c *gin.Context) {
	h.GetSettings(c)
}

// AdminUpdateSettings 管理接口：批量更新设置
func (h *Handler) AdminUpdateSettings(c *gin.Context) {
	var req map[string]string
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	tx, err := h.DB.Begin()
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "事务开启失败")
		return
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO site_settings (key, value, updated_at) VALUES (?, ?, datetime('now'))
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = datetime('now')
	`)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "准备语句失败")
		return
	}
	defer stmt.Close()

	for k, v := range req {
		if _, err := stmt.Exec(k, v); err != nil {
			utils.Fail(c, http.StatusInternalServerError, "更新设置失败")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		utils.Fail(c, http.StatusInternalServerError, "提交事务失败")
		return
	}

	utils.OK(c, nil)
}
