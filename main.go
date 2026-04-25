package main

import (
	"log"
	"net/http"
	"user-subscriptions-service/internal/config"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.GetConfig()
	if err != nil {
		log.Fatal("config error:", err)
	}

	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "OK",
		})
	})
	err = router.Run(":" + cfg.Port)
	if err != nil {
		return
	}
}
