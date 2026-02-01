package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// Define a simple GET endpoint
	r.GET("/status", func(c *gin.Context) {
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{
			"message": "ok",
		})
	})

	// Start server on port 8888 (default)
	// Server will listen on 0.0.0.0:8888 (localhost:8888 on Windows)

	fmt.Println("Start Server on 8888")
	if err := r.Run(":8888"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}

	fmt.Println("End Server on 8888")
}
