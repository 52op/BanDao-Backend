package handlers

import (
	"net/http"

	"bandao-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// ListTools 返回已启用的工具列表（公开 API）
func (h *Handler) ListTools(c *gin.Context) {
	rows, err := h.DB.Query(`
		SELECT t.slug, t.name, t.description, t.icon, t.category_slug, t.sort_order, t.needs_unlock, t.processor,
		       c.name as category_name
		FROM tools t
		JOIN categories c ON t.category_slug = c.slug
		WHERE t.enabled = 1 AND c.enabled = 1
		ORDER BY t.sort_order, t.id
	`)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询工具列表失败")
		return
	}
	defer rows.Close()

	type ToolItem struct {
		Slug         string `json:"slug"`
		Name         string `json:"name"`
		Description  string `json:"description"`
		Icon         string `json:"icon"`
		CategorySlug string `json:"category_slug"`
		CategoryName string `json:"category_name"`
		SortOrder    int    `json:"sort_order"`
		NeedsUnlock  bool   `json:"needs_unlock"`
		Processor    string `json:"processor"`
	}

	var tools []ToolItem
	for rows.Next() {
		var t ToolItem
		var unlock int
		if err := rows.Scan(&t.Slug, &t.Name, &t.Description, &t.Icon, &t.CategorySlug, &t.SortOrder, &unlock, &t.Processor, &t.CategoryName); err != nil {
			continue
		}
		t.NeedsUnlock = unlock == 1
		tools = append(tools, t)
	}

	if tools == nil {
		tools = []ToolItem{}
	}
	utils.OK(c, tools)
}

// GetTool 返回单个工具元数据（公开 API）
func (h *Handler) GetTool(c *gin.Context) {
	slug := c.Param("slug")

	type ToolItem struct {
		Slug         string `json:"slug"`
		Name         string `json:"name"`
		Description  string `json:"description"`
		Icon         string `json:"icon"`
		CategorySlug string `json:"category_slug"`
		SortOrder    int    `json:"sort_order"`
		NeedsUnlock  bool   `json:"needs_unlock"`
		Processor    string `json:"processor"`
	}

	var t ToolItem
	var unlock int
	err := h.DB.QueryRow(`
		SELECT slug, name, description, icon, category_slug, sort_order, needs_unlock, processor
		FROM tools WHERE slug = ?
	`, slug).Scan(&t.Slug, &t.Name, &t.Description, &t.Icon, &t.CategorySlug, &t.SortOrder, &unlock, &t.Processor)
	if err != nil {
		utils.Fail(c, http.StatusNotFound, "工具不存在")
		return
	}
	t.NeedsUnlock = unlock == 1
	utils.OK(c, t)
}

// AdminListTools 管理接口：返回所有工具（含 disabled）
func (h *Handler) AdminListTools(c *gin.Context) {
	rows, err := h.DB.Query(`
		SELECT t.id, t.slug, t.name, t.description, t.icon, t.category_slug, t.sort_order, t.enabled, t.needs_unlock, t.processor, t.created_at, t.updated_at
		FROM tools t
		ORDER BY t.sort_order, t.id
	`)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询工具列表失败")
		return
	}
	defer rows.Close()

	type ToolAdmin struct {
		ID           int    `json:"id"`
		Slug         string `json:"slug"`
		Name         string `json:"name"`
		Description  string `json:"description"`
		Icon         string `json:"icon"`
		CategorySlug string `json:"category_slug"`
		SortOrder    int    `json:"sort_order"`
		Enabled      bool   `json:"enabled"`
		NeedsUnlock  bool   `json:"needs_unlock"`
		Processor    string `json:"processor"`
		CreatedAt    string `json:"created_at"`
		UpdatedAt    string `json:"updated_at"`
	}

	var tools []ToolAdmin
	for rows.Next() {
		var t ToolAdmin
		var enabled, unlock int
		if err := rows.Scan(&t.ID, &t.Slug, &t.Name, &t.Description, &t.Icon, &t.CategorySlug, &t.SortOrder, &enabled, &unlock, &t.Processor, &t.CreatedAt, &t.UpdatedAt); err != nil {
			continue
		}
		t.Enabled = enabled == 1
		t.NeedsUnlock = unlock == 1
		tools = append(tools, t)
	}

	if tools == nil {
		tools = []ToolAdmin{}
	}
	utils.OK(c, tools)
}

// AdminUpdateTool 管理接口：更新工具
func (h *Handler) AdminUpdateTool(c *gin.Context) {
	slug := c.Param("slug")

	var req struct {
		Name         string `json:"name"`
		Description  string `json:"description"`
		Icon         string `json:"icon"`
		CategorySlug string `json:"category_slug"`
		SortOrder    int    `json:"sort_order"`
		Enabled      *bool  `json:"enabled"`
		NeedsUnlock  *bool  `json:"needs_unlock"`
		Processor    string `json:"processor"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	// 先查是否存在
	var id int
	if err := h.DB.QueryRow("SELECT id FROM tools WHERE slug = ?", slug).Scan(&id); err != nil {
		utils.Fail(c, http.StatusNotFound, "工具不存在")
		return
	}

	updates := []string{}
	args := []interface{}{}

	if req.Name != "" {
		updates = append(updates, "name = ?")
		args = append(args, req.Name)
	}
	if req.Description != "" {
		updates = append(updates, "description = ?")
		args = append(args, req.Description)
	}
	if req.Icon != "" {
		updates = append(updates, "icon = ?")
		args = append(args, req.Icon)
	}
	if req.CategorySlug != "" {
		updates = append(updates, "category_slug = ?")
		args = append(args, req.CategorySlug)
	}
	if req.SortOrder != 0 {
		updates = append(updates, "sort_order = ?")
		args = append(args, req.SortOrder)
	}
	if req.Enabled != nil {
		v := 0
		if *req.Enabled {
			v = 1
		}
		updates = append(updates, "enabled = ?")
		args = append(args, v)
	}
	if req.NeedsUnlock != nil {
		v := 0
		if *req.NeedsUnlock {
			v = 1
		}
		updates = append(updates, "needs_unlock = ?")
		args = append(args, v)
	}
	if req.Processor != "" {
		updates = append(updates, "processor = ?")
		args = append(args, req.Processor)
	}

	if len(updates) == 0 {
		utils.OK(c, nil)
		return
	}

	updates = append(updates, "updated_at = datetime('now')")
	args = append(args, slug)

	query := "UPDATE tools SET " + joinStrings(updates, ", ") + " WHERE slug = ?"
	if _, err := h.DB.Exec(query, args...); err != nil {
		utils.Fail(c, http.StatusInternalServerError, "更新工具失败")
		return
	}

	utils.OK(c, nil)
}

// AdminReorderTools 管理接口：批量排序
func (h *Handler) AdminReorderTools(c *gin.Context) {
	var req struct {
		Items []struct {
			Slug      string `json:"slug"`
			SortOrder int    `json:"sort_order"`
		} `json:"items"`
	}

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

	stmt, err := tx.Prepare("UPDATE tools SET sort_order = ?, updated_at = datetime('now') WHERE slug = ?")
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "准备语句失败")
		return
	}
	defer stmt.Close()

	for _, item := range req.Items {
		if _, err := stmt.Exec(item.SortOrder, item.Slug); err != nil {
			utils.Fail(c, http.StatusInternalServerError, "排序更新失败")
			return
		}
	}

	if err := tx.Commit(); err != nil {
		utils.Fail(c, http.StatusInternalServerError, "提交事务失败")
		return
	}

	utils.OK(c, nil)
}

func joinStrings(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}
