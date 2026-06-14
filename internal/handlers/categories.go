package handlers

import (
	"net/http"

	"bandao-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// ListCategories 返回已启用的分类列表（公开 API）
func (h *Handler) ListCategories(c *gin.Context) {
	rows, err := h.DB.Query(`
		SELECT slug, name, sort_order
		FROM categories
		WHERE enabled = 1
		ORDER BY sort_order, id
	`)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询分类列表失败")
		return
	}
	defer rows.Close()

	type CategoryItem struct {
		Slug      string `json:"slug"`
		Name      string `json:"name"`
		SortOrder int    `json:"sort_order"`
	}

	var cats []CategoryItem
	for rows.Next() {
		var cat CategoryItem
		if err := rows.Scan(&cat.Slug, &cat.Name, &cat.SortOrder); err != nil {
			continue
		}
		cats = append(cats, cat)
	}

	if cats == nil {
		cats = []CategoryItem{}
	}
	utils.OK(c, cats)
}

// AdminListCategories 管理接口：返回所有分类（含 disabled）
func (h *Handler) AdminListCategories(c *gin.Context) {
	rows, err := h.DB.Query(`
		SELECT id, slug, name, sort_order, enabled, created_at, updated_at
		FROM categories
		ORDER BY sort_order, id
	`)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询分类列表失败")
		return
	}
	defer rows.Close()

	type CategoryAdmin struct {
		ID        int    `json:"id"`
		Slug      string `json:"slug"`
		Name      string `json:"name"`
		SortOrder int    `json:"sort_order"`
		Enabled   bool   `json:"enabled"`
		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
	}

	var cats []CategoryAdmin
	for rows.Next() {
		var cat CategoryAdmin
		var enabled int
		if err := rows.Scan(&cat.ID, &cat.Slug, &cat.Name, &cat.SortOrder, &enabled, &cat.CreatedAt, &cat.UpdatedAt); err != nil {
			continue
		}
		cat.Enabled = enabled == 1
		cats = append(cats, cat)
	}

	if cats == nil {
		cats = []CategoryAdmin{}
	}
	utils.OK(c, cats)
}

// AdminCreateCategory 管理接口：创建分类
func (h *Handler) AdminCreateCategory(c *gin.Context) {
	var req struct {
		Slug      string `json:"slug"`
		Name      string `json:"name"`
		SortOrder int    `json:"sort_order"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	if req.Slug == "" || req.Name == "" {
		utils.Fail(c, http.StatusBadRequest, "slug 和 name 不能为空")
		return
	}

	result, err := h.DB.Exec(
		`INSERT INTO categories (slug, name, sort_order) VALUES (?, ?, ?)`,
		req.Slug, req.Name, req.SortOrder,
	)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "创建分类失败: "+err.Error())
		return
	}

	id, _ := result.LastInsertId()
	utils.OK(c, gin.H{"id": id})
}

// AdminUpdateCategory 管理接口：更新分类
func (h *Handler) AdminUpdateCategory(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Slug      string `json:"slug"`
		Name      string `json:"name"`
		SortOrder *int   `json:"sort_order"`
		Enabled   *bool  `json:"enabled"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	updates := []string{}
	args := []interface{}{}

	if req.Slug != "" {
		updates = append(updates, "slug = ?")
		args = append(args, req.Slug)
	}
	if req.Name != "" {
		updates = append(updates, "name = ?")
		args = append(args, req.Name)
	}
	if req.SortOrder != nil {
		updates = append(updates, "sort_order = ?")
		args = append(args, *req.SortOrder)
	}
	if req.Enabled != nil {
		v := 0
		if *req.Enabled {
			v = 1
		}
		updates = append(updates, "enabled = ?")
		args = append(args, v)
	}

	if len(updates) == 0 {
		utils.OK(c, nil)
		return
	}

	updates = append(updates, "updated_at = datetime('now')")
	args = append(args, id)

	query := "UPDATE categories SET " + joinStrings(updates, ", ") + " WHERE id = ?"
	if _, err := h.DB.Exec(query, args...); err != nil {
		utils.Fail(c, http.StatusInternalServerError, "更新分类失败")
		return
	}

	utils.OK(c, nil)
}

// AdminDeleteCategory 管理接口：删除分类
func (h *Handler) AdminDeleteCategory(c *gin.Context) {
	id := c.Param("id")

	// 检查是否有工具使用此分类
	var count int
	if err := h.DB.QueryRow("SELECT COUNT(*) FROM tools WHERE category_slug = (SELECT slug FROM categories WHERE id = ?)", id).Scan(&count); err == nil && count > 0 {
		utils.Fail(c, http.StatusBadRequest, "该分类下还有工具，无法删除")
		return
	}

	if _, err := h.DB.Exec("DELETE FROM categories WHERE id = ?", id); err != nil {
		utils.Fail(c, http.StatusInternalServerError, "删除分类失败")
		return
	}

	utils.OK(c, nil)
}
