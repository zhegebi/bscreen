package main

import (
	"bscreen-backend/api"
	"bscreen-backend/db"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// init logger
	handler := slog.NewTextHandler(os.Stdout, nil)
	logger := slog.New(handler)
	logger.Info("logger initialized")

	// init db
	_, err := db.Open("data/app.db")
	if err != nil {
		logger.Error("open db failed", "error", err)
		os.Exit(1)
	}
	logger.Info("db initialized")

	// init gin
	r := gin.New()
	r.Use(gin.Recovery())
	apiRoot := r.Group("/api")
	api.RegisterRoutes(apiRoot)
	err = r.SetTrustedProxies([]string{"127.0.0.1"})
	if err != nil {
		logger.Error("set trusted proxies failed", "error", err)
	}
	logger.Info("gin initialized")

	// start server
	if err := r.Run(":8080"); err != nil {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
