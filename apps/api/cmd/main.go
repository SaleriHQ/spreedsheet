package main

import (
	"log"
	"os"

	"spreadsheet/api/internal/collab"
	"spreadsheet/api/internal/config"
	"spreadsheet/api/internal/db"
	"spreadsheet/api/internal/handler"
	"spreadsheet/api/internal/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	if err := db.Init(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	if cfg.ResetDBOnStart {
		if cfg.APPEnv == "production" {
			log.Fatalf("REFUSE to reset database in production (RESET_DB_ON_START=true)")
		}
		if err := db.ResetAllData(); err != nil {
			log.Fatalf("Failed to reset database on start: %v", err)
		}
		log.Println("Database data reset on startup (RESET_DB_ON_START=true)")
	}

	if err := os.MkdirAll(cfg.UploadDir+"/files", 0755); err != nil {
		log.Printf("Warning: Failed to create upload directory: %v", err)
	}
	if err := os.MkdirAll(cfg.UploadDir+"/avatars", 0755); err != nil {
		log.Printf("Warning: Failed to create avatar directory: %v", err)
	}

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})

	r.Static("/uploads", cfg.UploadDir)
	collabHandler := collab.NewCollabHandler(cfg)
	r.GET("/collab/:docId", collabHandler.HandleWebSocket)

	api := r.Group("/api")
	{
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", handler.NewAuthHandler(cfg).Register)
			authGroup.POST("/login", handler.NewAuthHandler(cfg).Login)
			authGroup.POST("/refresh", handler.NewAuthHandler(cfg).Refresh)
			authGroup.GET("/me", middleware.AuthMiddleware(cfg), handler.NewAuthHandler(cfg).Me)
		}

		api.GET("/docs", middleware.AuthMiddleware(cfg), handler.ListDocs)
		api.POST("/docs", middleware.AuthMiddleware(cfg), handler.CreateDoc)
		api.GET("/docs/:id", middleware.AuthMiddleware(cfg), handler.GetDoc)
		api.PUT("/docs/:id", middleware.AuthMiddleware(cfg), handler.UpdateDoc)
		api.DELETE("/docs/:id", middleware.AuthMiddleware(cfg), handler.DeleteDoc)

		api.GET("/docs/:id/tables", middleware.AuthMiddleware(cfg), handler.ListTables)
		api.POST("/docs/:id/tables", middleware.AuthMiddleware(cfg), handler.CreateTable)
		api.PUT("/docs/:id/tables/:tid", middleware.AuthMiddleware(cfg), handler.UpdateTable)
		api.DELETE("/docs/:id/tables/:tid", middleware.AuthMiddleware(cfg), handler.DeleteTable)

		api.GET("/tables/:tid/rows", middleware.AuthMiddleware(cfg), handler.ListRows)
		api.GET("/tables/:tid/columns/:cid/options", middleware.AuthMiddleware(cfg), handler.GetColumnOptions)
		api.POST("/tables/:tid/rows", middleware.AuthMiddleware(cfg), handler.CreateRow)
		api.PUT("/tables/:tid/rows/:rid", middleware.AuthMiddleware(cfg), handler.UpdateRow)
		api.DELETE("/tables/:tid/rows/:rid", middleware.AuthMiddleware(cfg), handler.DeleteRow)
		api.POST("/tables/:tid/rows/batch", middleware.AuthMiddleware(cfg), handler.BatchCreateRows)
		api.PUT("/tables/:tid/rows/batch", middleware.AuthMiddleware(cfg), handler.BatchUpdateRows)
		api.DELETE("/tables/:tid/rows/batch", middleware.AuthMiddleware(cfg), handler.BatchDeleteRows)

		uploadHandler := handler.NewUploadHandler(cfg)
		api.POST("/upload", middleware.AuthMiddleware(cfg), uploadHandler.UploadFile)
		api.POST("/upload/avatar", middleware.AuthMiddleware(cfg), uploadHandler.UploadAvatar)

		api.GET("/users/search", middleware.AuthMiddleware(cfg), handler.SearchUsers)

		api.GET("/collab/:docId", collabHandler.HandleWebSocket)
	}

	port := cfg.APP_PORT
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
