package handlers

import (
	"net/http"

	"bandao-backend/internal/utils"

	"github.com/gin-gonic/gin"
)

// AdminListUsers 管理接口：用户列表
func (h *Handler) AdminListUsers(c *gin.Context) {
	rows, err := h.DB.Query(`
		SELECT id, email, name, role, is_unlocked, unlock_expires_at, avatar_url, last_login_at, created_at
		FROM users
		ORDER BY created_at DESC
	`)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "查询用户列表失败")
		return
	}
	defer rows.Close()

	type UserItem struct {
		ID               int     `json:"id"`
		Email            string  `json:"email"`
		Name             string  `json:"name"`
		Role             string  `json:"role"`
		IsUnlocked       bool    `json:"is_unlocked"`
		UnlockExpiresAt  *string `json:"unlock_expires_at"`
		AvatarURL        *string `json:"avatar_url"`
		LastLoginAt      *string `json:"last_login_at"`
		CreatedAt        string  `json:"created_at"`
	}

	var users []UserItem
	for rows.Next() {
		var u UserItem
		var unlocked int
		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &unlocked, &u.UnlockExpiresAt, &u.AvatarURL, &u.LastLoginAt, &u.CreatedAt); err != nil {
			continue
		}
		u.IsUnlocked = unlocked == 1
		users = append(users, u)
	}

	if users == nil {
		users = []UserItem{}
	}
	utils.OK(c, users)
}

// AdminUpdateUser 管理接口：更新用户（角色、解锁状态）
func (h *Handler) AdminUpdateUser(c *gin.Context) {
	id := c.Param("id")

	var req struct {
		Role            *string `json:"role"`
		IsUnlocked      *bool   `json:"is_unlocked"`
		UnlockExpiresAt *string `json:"unlock_expires_at"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	updates := []string{}
	args := []interface{}{}

	if req.Role != nil {
		updates = append(updates, "role = ?")
		args = append(args, *req.Role)
	}
	if req.IsUnlocked != nil {
		v := 0
		if *req.IsUnlocked {
			v = 1
		}
		updates = append(updates, "is_unlocked = ?")
		args = append(args, v)
	}
	if req.UnlockExpiresAt != nil {
		updates = append(updates, "unlock_expires_at = ?")
		args = append(args, *req.UnlockExpiresAt)
	}

	if len(updates) == 0 {
		utils.OK(c, nil)
		return
	}

	args = append(args, id)
	query := "UPDATE users SET " + joinStrings(updates, ", ") + " WHERE id = ?"
	if _, err := h.DB.Exec(query, args...); err != nil {
		utils.Fail(c, http.StatusInternalServerError, "更新用户失败")
		return
	}

	utils.OK(c, nil)
}

// SSOUserSync SSO 同步影子账户（由 Next.js 代理调用）
func (h *Handler) SSOUserSync(c *gin.Context) {
	var req struct {
		UserID    int    `json:"user_id"`
		Email     string `json:"email"`
		Name      string `json:"name"`
		AvatarURL string `json:"avatar_url"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, http.StatusBadRequest, "请求参数错误")
		return
	}

	// Upsert 影子账户
	_, err := h.DB.Exec(`
		INSERT INTO users (id, email, name, avatar_url, last_login_at)
		VALUES (?, ?, ?, ?, datetime('now'))
		ON CONFLICT(id) DO UPDATE SET
			email = excluded.email,
			name = excluded.name,
			avatar_url = excluded.avatar_url,
			last_login_at = datetime('now')
	`, req.UserID, req.Email, req.Name, req.AvatarURL)
	if err != nil {
		utils.Fail(c, http.StatusInternalServerError, "同步用户失败")
		return
	}

	// 返回用户信息（含角色、解锁状态）
	var role string
	var isUnlocked int
	h.DB.QueryRow("SELECT role, is_unlocked FROM users WHERE id = ?", req.UserID).Scan(&role, &isUnlocked)

	utils.OK(c, gin.H{
		"id":          req.UserID,
		"role":        role,
		"is_unlocked": isUnlocked == 1,
	})
}
