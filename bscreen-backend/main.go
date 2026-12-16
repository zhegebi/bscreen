package main

import (
	"bscreen-backend/api"
	"bscreen-backend/db"
	"log/slog"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	// init logger
	slogHandler := slog.NewTextHandler(os.Stdout, nil)
	logger := slog.New(slogHandler)
	slog.SetDefault(logger)
	slog.Info("logger initialized")

	// init db
	slog.Info("init db...")
	gdb, err := db.Init("data/app.db", true)
	if err != nil {
		slog.Error("init db failed", "error", err)
		os.Exit(1)
	}
	slog.Info("db initialized")

	// get config from env
	LIVEKIT_URL := os.Getenv("LIVEKIT_URL")
	LIVEKIT_API_KEY := os.Getenv("LIVEKIT_API_KEY")
	LIVEKIT_API_SECRET := os.Getenv("LIVEKIT_API_SECRET")
	if LIVEKIT_URL == "" || LIVEKIT_API_KEY == "" || LIVEKIT_API_SECRET == "" {
		slog.Error("LIVEKIT_URL, LIVEKIT_API_KEY, and LIVEKIT_API_SECRET are not set")
		os.Exit(1)
	}
	JWT_SECRET := os.Getenv("JWT_SECRET")
	if JWT_SECRET == "" {
		slog.Error("JWT_SECRET is not set")
		os.Exit(1)
	}

	// init user API Handler
	userHandler := api.NewUserHandler(gdb, []byte(JWT_SECRET), 7*24*time.Hour)

	// init gin
	slog.Info("init gin...")
	r := gin.New()
	r.Use(gin.Recovery())
	apiRoot := r.Group("/api")
	userHandler.RegisterRoutes(apiRoot)
	err = r.SetTrustedProxies([]string{"127.0.0.1"})
	if err != nil {
		slog.Error("set trusted proxies failed", "error", err)
	}
	slog.Info("gin initialized")

	// start server
	slog.Info("start server...")
	if err := r.Run(":8080"); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}
