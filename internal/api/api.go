package api

import (
	"net/http"

	"github.com/fadecsolution/security-engine/internal/ai"
	"github.com/fadecsolution/security-engine/internal/config"
	"github.com/fadecsolution/security-engine/internal/httpapi"
	"github.com/fadecsolution/security-engine/internal/middleware"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Server struct {
	Config    config.Config
	DB        *mongo.Database
	Assistant *ai.Assistant
}

func NewServer(cfg config.Config, db *mongo.Database) *Server {
	return &Server{
		Config:    cfg,
		DB:        db,
		Assistant: ai.NewAssistant(),
	}
}

func (s *Server) RegisterRoutes(r *gin.Engine) {
	r.GET("/", s.Root)
	r.GET("/api/health", s.Health)

	authHandler := httpapi.NewAuthHandler(s.Config, s.DB)

	apiGroup := r.Group("/api")
	{
		authGroup := apiGroup.Group("/auth")
		{
			authGroup.POST("/register", authHandler.Register)
			authGroup.POST("/login", authHandler.Login)
			authGroup.POST("/google", authHandler.GoogleLogin)
			authGroup.GET("/me", middleware.AuthRequired(s.Config), authHandler.Me)
		}

		protected := apiGroup.Group("")
		protected.Use(middleware.AuthRequired(s.Config))
		{
			protected.POST("/assistant/explain-finding", s.ExplainFinding)
			protected.GET("/assistant/status", s.AssistantStatus)

			protected.POST("/scans/start", s.StartScan)
			protected.GET("/scans/:id", s.GetScan)
			protected.GET("/scans/:id/findings", s.GetScanFindings)
		}
	}
}

func (s *Server) Root(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"service": "Security Engine API",
		"status":  "running",
	})
}

func (s *Server) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"service": "security-engine-api",
	})
}

func (s *Server) AssistantStatus(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"ok":      true,
		"module":  "ai-remediation-assistant",
		"mode":    "defensive",
		"enabled": true,
	})
}

func (s *Server) ExplainFinding(c *gin.Context) {
	var req ai.FindingInput

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	result := s.Assistant.ExplainFinding(c.Request.Context(), req)

	c.JSON(http.StatusOK, gin.H{
		"finding":     req,
		"remediation": result,
	})
}

func (s *Server) StartScan(c *gin.Context) {
	c.JSON(http.StatusAccepted, gin.H{
		"message": "scan queued",
		"status":  "queued",
	})
}

func (s *Server) GetScan(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"id":       c.Param("id"),
		"status":   "running",
		"progress": 25,
	})
}

func (s *Server) GetScanFindings(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"scanId":   c.Param("id"),
		"findings": []any{},
	})
}
