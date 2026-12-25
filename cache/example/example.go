package main

import (
	"log"
	"strconv"
	"time"

	"github.com/gin-gonic/contrib/cache"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	store := cache.NewInMemoryStore(time.Second)
	// Cached Page
	r.GET("/ping", func(c *gin.Context) {
		c.String(200, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	r.GET("/cache_ping", cache.CachePage(store, time.Minute, func(c *gin.Context) {
		c.String(200, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	}))

	// Listen and Server in 0.0.0.0:8080
	log.Fatal(r.Run(":8080"))
}
