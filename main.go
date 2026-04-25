package main

import (
	"log"
	"net/http"
	"user-subscriptions-service/internal/config"
	"user-subscriptions-service/internal/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.GetConfig()
	if err != nil {
		log.Fatal("config error:", err)
	}

	logg := logger.New(cfg.LogLevel)
	defer logg.Sync()

	logg.Info("service starting",
		zap.String("version", "0.1.0"),
		zap.String("port", cfg.Port),
	)

	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "OK",
		})
	})

	logg.Info("http server starting", zap.String("addr", ":"+cfg.Port))
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
