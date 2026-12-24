package main

import (
	"log"
	"strconv"
	"time"

	"github.com/gin-gonic/contrib/secure"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.Use(secure.Secure(secure.Options{
		AllowedHosts:          []string{"example.com", "ssl.example.com"},
		SSLRedirect:           true,
		SSLHost:               "ssl.example.com",
		SSLProxyHeaders:       map[string]string{"X-Forwarded-Proto": "https"},
		STSSeconds:            315360000,
		STSIncludeSubdomains:  true,
		FrameDeny:             true,
		ContentTypeNosniff:    true,
		BrowserXssFilter:      true,
		ContentSecurityPolicy: "default-src 'self'",
	}))

	r.GET("/ping", func(c *gin.Context) {
		c.String(200, "pong "+strconv.FormatInt(time.Now().Unix(), 10))
	})

	// Listen and Server in 0.0.0.0:8080
	log.Fatal(r.Run(":8080"))
}
