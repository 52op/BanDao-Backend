package handlers

import (
	"database/sql"

	"bandao-backend/internal/config"
	"bandao-backend/internal/services"
)

type Handler struct {
	DB    *sql.DB
	Cfg   *config.Config
	Queue *services.TaskQueue
}

func New(db *sql.DB, cfg *config.Config, queue *services.TaskQueue) *Handler {
	return &Handler{DB: db, Cfg: cfg, Queue: queue}
}
