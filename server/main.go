package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"rent-house/config"
	"rent-house/database"
	"rent-house/handler"
	"rent-house/middleware"
	"rent-house/model"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	opts := config.LoadSurveyOptions()

	db := database.Init(cfg.DBPath)
	defer db.Close()
	database.SeedAdmin(db, cfg.AdminUser, cfg.AdminPass, cfg.AdminName)

	agentRepo := &model.AgentRepo{DB: db}
	linkRepo := &model.SurveyLinkRepo{DB: db}
	submissionRepo := &model.SubmissionRepo{DB: db}

	r := gin.Default()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api")
	{
		authHandler := &handler.AuthHandler{AgentRepo: agentRepo, Cfg: cfg}
		authHandler.Register(api)

		publicHandler := &handler.PublicHandler{
			LinkRepo:       linkRepo,
			SubmissionRepo: submissionRepo,
			Options:        opts,
			Cfg:            cfg,
		}
		publicHandler.Register(api)

		agentHandler := &handler.AgentHandler{
			AgentRepo:      agentRepo,
			LinkRepo:       linkRepo,
			SubmissionRepo: submissionRepo,
			Cfg:            cfg,
		}
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		agentHandler.Register(protected)
	}

	serveStatic(r)

	log.Printf("server starting on %s", cfg.ServerAddr)
	if err := r.Run(cfg.ServerAddr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

func serveStatic(r *gin.Engine) {
	distDir := "../web/dist"
	if _, err := os.Stat(distDir); os.IsNotExist(err) {
		distDir = "web/dist"
	}
	if _, err := os.Stat(distDir); os.IsNotExist(err) {
		log.Println("no web/dist, skip static serving (run: cd web && npm run build)")
		return
	}
	log.Printf("serving frontend from %s", distDir)
	r.Static("/assets", distDir+"/assets")
	r.GET("/favicon.svg", func(c *gin.Context) {
		c.File(distDir + "/favicon.svg")
	})
	r.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api") {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		filePath := distDir + path
		if info, err := os.Stat(filePath); err == nil && !info.IsDir() {
			c.File(filePath)
			return
		}
		c.File(distDir + "/index.html")
	})
}
