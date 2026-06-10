package service

import (
	"database/sql"
	"github.com/CodingFervor/ai-serving-platform/internal/database"
	"github.com/CodingFervor/ai-serving-platform/internal/repository"
)

type Context struct{ repo *repository.Repository }
func NewContext() *Context { return &Context{repo: repository.New(database.DB)} }
func (c *Context) Repo() *repository.Repository { return c.repo }

func (c *Context) HealthCheck() map[string]string {
	status := map[string]string{}
	if database.DB != nil {
		if err := database.DB.Ping(); err != nil { status["database"] = "unhealthy" } else { status["database"] = "healthy" }
	}
	return status
}
