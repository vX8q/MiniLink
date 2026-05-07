package main

import (
	"log"
	"os"
	"time"

	"shorty/internal/cache"
	storage "shorty/internal/db"
	"shorty/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "shorty.db"
	}

	store, err := storage.NewSQLiteStorage(dbPath)
	if err != nil {
		log.Fatalf("failed to open storage: %v", err)
	}
	defer store.Close()

	memCache := cache.NewMemoryCache(10000, time.Hour)

	h := handler.New(memCache, store)

	router := gin.Default()

	router.LoadHTMLGlob("interface/*")
	router.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})

	router.POST("/shorten", h.Shorten)
	router.GET("/:code", h.Redirect)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	log.Println("Server running on :8080")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
