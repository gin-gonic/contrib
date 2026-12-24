package main

import (
	"log"
	"strconv"
	"time"

	"github.com/gin-gonic/contrib/gzip"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.Use(gzip.Gzip(gzip.DefaultCompression))
	r.GET("/ping", func(c *gin.Context) {
		c.String(200, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// Listen and Server in 0.0.0.0:8080
	log.Fatal(r.Run(":8080"))
}
