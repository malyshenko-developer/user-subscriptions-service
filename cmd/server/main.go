package main

import (
	"log"
	"net/http"
	"user-subscriptions-service/internal/config"
	"user-subscriptions-service/internal/handlers"
	"user-subscriptions-service/internal/logger"
	"user-subscriptions-service/internal/repository"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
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

	db, err := gorm.Open(postgres.Open(cfg.DBUrl), &gorm.Config{})
	if err != nil {
		logg.Fatal("GORM connect failed", zap.Error(err))
	}
	logg.Info("GORM connected")

	repo := repository.NewSubscriptionRepository(db)
	h := handlers.NewHandler(repo)

	router := gin.Default()
	router.GET("/health", healthHandler)

	api := router.Group("/api/v1")
	{
		api.POST("/subscriptions", h.CreateSubscription)
		api.GET("/subscriptions", h.GetSubscriptions)
		api.GET("/subscriptions/sum", h.SumByPeriod)
		api.GET("/subscriptions/:id", h.GetSubscriptionByID)
		api.PUT("/subscriptions/:id", h.UpdateSubscription)
		api.DELETE("/subscriptions/:id", h.DeleteSubscription)
	}

	logg.Info("starting", zap.String("port", cfg.Port))
	if err := router.Run(":" + cfg.Port); err != nil {
		logg.Fatal("router failed", zap.Error(err))
	}
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "OK",
		"version": "0.1.0",
	})
}
