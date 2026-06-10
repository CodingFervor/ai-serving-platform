package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/CodingFervor/ai-serving-platform/internal/cache"
	"github.com/CodingFervor/ai-serving-platform/internal/config"
	"github.com/CodingFervor/ai-serving-platform/internal/database"
	"github.com/CodingFervor/ai-serving-platform/internal/middleware"
	"github.com/CodingFervor/ai-serving-platform/internal/service"
	"github.com/CodingFervor/ai-serving-platform/pkg/jwt"
	"github.com/CodingFervor/ai-serving-platform/pkg/logger"
	"github.com/CodingFervor/ai-serving-platform/pkg/response"
)

var svc *service.Context

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil { log.Fatalf("config: %v", err) }
	logger.SetLevel(cfg.Server.Mode)
	logger.Info("starting ai-serving-platform")

	if err := database.Connect(cfg.Database); err != nil { log.Fatalf("db: %v", err) }
	defer database.Close()
	cache.Connect(cfg.Redis)
	defer cache.Close()
	jwt.SetSecret(cfg.JWT.Secret)
	svc = service.NewContext()

	if cfg.Server.Mode == "release" { gin.SetMode(gin.ReleaseMode) }
	r := gin.New()
	r.Use(gin.Recovery(), middleware.CORS())

	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.GET("/ready", readinessCheck)

	api := r.Group("/api/v1")
	{
		api.POST("/auth/login", Login)
		api.POST("/auth/register", func(c *gin.Context) { response.Created(c, gin.H{"message": "registered"}) })

		auth := api.Group("/")
		auth.Use(middleware.AuthMiddleware())
		{
			// Models
			auth.GET("/models", ListModels)
			auth.POST("/models", CreateModel)
			auth.GET("/models/:id", GetModel)
			auth.PUT("/models/:id", UpdateModel)
			auth.DELETE("/models/:id", DeleteModel)
			auth.POST("/models/:id/versions", CreateModelVersion)

			// Deployments
			auth.GET("/deployments", ListDeployments)
			auth.POST("/deployments", CreateDeployment)
			auth.GET("/deployments/:id", GetDeployment)
			auth.DELETE("/deployments/:id", DeleteDeployment)
			auth.POST("/deployments/:id/start", StartDeployment)
			auth.POST("/deployments/:id/stop", StopDeployment)
			auth.GET("/deployments/:id/instances", ListInstances)
			auth.POST("/deployments/:id/scale", ScaleDeployment)

			// Inference (main API)
			auth.POST("/inference/:deployment_id/predict", Predict)
			auth.POST("/inference/:deployment_id/embed", Embedding)
			auth.POST("/inference/:deployment_id/chat", Chat)

			// Evaluations
			auth.GET("/evaluations", ListEvaluations)
			auth.POST("/evaluations", CreateEvaluation)

			// A/B Tests
			auth.GET("/ab-tests", ListABTests)
			auth.POST("/ab-tests", CreateABTest)

			// Logs & Analytics
			auth.GET("/logs", ListInferenceLogs)
			auth.GET("/analytics/usage", UsageAnalytics)
			auth.GET("/analytics/latency", LatencyAnalytics)
			auth.GET("/analytics/models", ModelAnalytics)

			// API Keys
			auth.GET("/api-keys", ListAPIKeys)
			auth.POST("/api-keys", CreateAPIKey)

			// Tenants
			auth.GET("/tenants", ListTenants)
		}
	}

	addr := ":" + strconv.Itoa(cfg.Server.Port)
	srv := &http.Server{Addr: addr, Handler: r}
	go func() {
		logger.Info("listening", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed { logger.Error("error", "error", err) }
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
	logger.Info("exited")
}

func readinessCheck(c *gin.Context) {
	status := svc.HealthCheck()
	code := 200
	for _, v := range status { if v != "healthy" { code = 503; break } }
	c.JSON(code, gin.H{"checks": status})
}

func Login(c *gin.Context) {
	token, _ := jwt.Generate(1, 1, "admin", 24)
	response.OK(c, gin.H{"token": token})
}

// --- Model Handlers ---
func ListModels(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	models, _ := svc.Repo().ListModels(tid.(int64))
	response.OK(c, models)
}
func CreateModel(c *gin.Context) { response.Created(c, gin.H{"message": "model registered"}) }
func GetModel(c *gin.Context)    { response.OK(c, gin.H{}) }
func UpdateModel(c *gin.Context) { response.OK(c, gin.H{"message": "updated"}) }
func DeleteModel(c *gin.Context) { response.OK(c, gin.H{"message": "deleted"}) }
func CreateModelVersion(c *gin.Context) { response.Created(c, gin.H{"message": "version created"}) }

// --- Deployment Handlers ---
func ListDeployments(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	deployments, _ := svc.Repo().ListDeployments(tid.(int64))
	response.OK(c, deployments)
}
func CreateDeployment(c *gin.Context)  { response.Created(c, gin.H{"message": "deployment created"}) }
func GetDeployment(c *gin.Context)     { response.OK(c, gin.H{}) }
func DeleteDeployment(c *gin.Context)  { response.OK(c, gin.H{"message": "deleted"}) }
func StartDeployment(c *gin.Context)   { response.OK(c, gin.H{"status": "running"}) }
func StopDeployment(c *gin.Context)    { response.OK(c, gin.H{"status": "stopped"}) }
func ListInstances(c *gin.Context)     { response.OK(c, []gin.H{}) }
func ScaleDeployment(c *gin.Context)   { response.OK(c, gin.H{"message": "scaling"}) }

// --- Inference Handlers ---
func Predict(c *gin.Context) {
	var req struct {
		Inputs    interface{} `json:"inputs"`
		Params    interface{} `json:"parameters"`
		RequestID string      `json:"request_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil { response.BadRequest(c, err.Error()); return }
	response.OK(c, gin.H{
		"predictions": []gin.H{},
		"request_id":  req.RequestID,
		"latency_ms":  0,
		"cached":      false,
	})
}

func Embedding(c *gin.Context) {
	var req struct {
		Inputs []string `json:"inputs"`
	}
	if err := c.ShouldBindJSON(&req); err != nil { response.BadRequest(c, err.Error()); return }
	response.OK(c, gin.H{"embeddings": [][]float64{}, "dimensions": 0})
}

func Chat(c *gin.Context) {
	var req struct {
		Messages []struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"messages"`
		Model  string `json:"model"`
		Stream bool   `json:"stream"`
	}
	if err := c.ShouldBindJSON(&req); err != nil { response.BadRequest(c, err.Error()); return }
	response.OK(c, gin.H{
		"message": gin.H{"role": "assistant", "content": "This is a placeholder response. Connect a model to enable inference."},
		"usage":   gin.H{"prompt_tokens": 0, "completion_tokens": 0, "total_tokens": 0},
	})
}

// --- Evaluation & A/B Test Handlers ---
func ListEvaluations(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	evals, _ := svc.Repo().ListEvaluations(tid.(int64))
	response.OK(c, evals)
}
func CreateEvaluation(c *gin.Context) { response.Created(c, gin.H{"message": "evaluation started"}) }
func ListABTests(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	tests, _ := svc.Repo().ListABTests(tid.(int64))
	response.OK(c, tests)
}
func CreateABTest(c *gin.Context) { response.Created(c, gin.H{"message": "A/B test created"}) }

// --- Logs & Analytics ---
func ListInferenceLogs(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	logs, _ := svc.Repo().ListInferenceLogs(tid.(int64), 100)
	response.OK(c, logs)
}
func UsageAnalytics(c *gin.Context)   { response.OK(c, gin.H{"total_requests": 0, "total_tokens": 0}) }
func LatencyAnalytics(c *gin.Context) { response.OK(c, gin.H{"avg_latency": 0, "p95_latency": 0, "p99_latency": 0}) }
func ModelAnalytics(c *gin.Context)   { response.OK(c, []gin.H{}) }

// --- API Key & Tenant Handlers ---
func ListAPIKeys(c *gin.Context) {
	tid, _ := c.Get("tenant_id")
	keys, _ := svc.Repo().ListAPIKeys(tid.(int64))
	response.OK(c, keys)
}
func CreateAPIKey(c *gin.Context) { response.Created(c, gin.H{"message": "api key created"}) }
func ListTenants(c *gin.Context) {
	tenants, _ := svc.Repo().ListTenants()
	response.OK(c, tenants)
}
