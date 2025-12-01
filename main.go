package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	port          = flag.Int("port", 8080, "Server port")
	delayMin      = flag.Int("delay-min", 0, "Minimum response delay in milliseconds")
	delayMax      = flag.Int("delay-max", 0, "Maximum response delay in milliseconds")
	errorRate     = flag.Float64("error-rate", 0.0, "Random error rate (0.0 to 1.0)")
	enableLogging = flag.Bool("log", true, "Enable request logging")
)

func main() {
	flag.Parse()

	// Initialize random seed
	rand.Seed(time.Now().UnixNano())

	// Set Gin mode
	if !*enableLogging {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// CORS middleware
	router.Use(corsMiddleware())

	// Response delay middleware
	router.Use(delayMiddleware())

	// Random error middleware
	router.Use(errorMiddleware())

	// Health check endpoint
	router.GET("/health", healthCheck)
	router.GET("/", healthCheck)

	// Token endpoint
	router.GET("/v1/token/generate", generateToken)
	router.GET("/oauth/v1/generate", generateToken)

	// PIN verification endpoints
	router.POST("/checker/v1/pinbypin", verifyPIN)
	router.POST("/checker/v1/pin", verifyPIN)
	router.POST("/api/v1/verify-pin", verifyPIN)
	router.POST("/checker/v1/pins", verifyPINsBatch)
	router.POST("/api/v1/verify-pins", verifyPINsBatch)

	// TCC verification endpoints
	router.POST("/v1/kra-tcc/validate", checkTCC)
	router.POST("/api/v1/check-tcc", checkTCC)
	router.POST("/api/v1/check-tccs", checkTCCsBatch)

	// E-slip validation endpoint
	router.POST("/payment/checker/v1/eslip", validateEslip)
	router.POST("/api/v1/validate-eslip", validateEslip)

	// NIL return filing endpoint
	router.POST("/dtd/return/v1/nil", fileNILReturn)
	router.POST("/api/v1/file-nil-return", fileNILReturn)

	// Taxpayer details endpoint
	router.GET("/api/v1/taxpayer/:pin", getTaxpayerDetails)

	// Tax obligations endpoint
	router.POST("/dtd/checker/v1/obligation", getTaxObligations)
	router.GET("/api/v1/taxpayer/:pin/obligations", getTaxObligations)

	// Admin endpoints for testing
	router.GET("/admin/config", getConfig)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("🚀 KRA Mock Server starting on http://localhost%s", addr)
	log.Printf("📝 Health check: http://localhost%s/health", addr)
	log.Printf("⚙️  Configuration:")
	log.Printf("   - Delay: %d-%d ms", *delayMin, *delayMax)
	log.Printf("   - Error rate: %.1f%%", *errorRate*100)
	log.Printf("   - Logging: %v", *enableLogging)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// Middleware to add CORS headers
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

// Middleware to simulate network delay
func delayMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if *delayMax > 0 {
			delay := *delayMin
			if *delayMax > *delayMin {
				delay += rand.Intn(*delayMax - *delayMin)
			}
			time.Sleep(time.Duration(delay) * time.Millisecond)
		}
		c.Next()
	}
}

// Middleware to simulate random errors
func errorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip for health check and admin endpoints
		if c.Request.URL.Path == "/health" || c.Request.URL.Path == "/" || c.Request.URL.Path == "/admin/config" {
			c.Next()
			return
		}

		if *errorRate > 0 && rand.Float64() < *errorRate {
			errorType := rand.Intn(3)
			switch errorType {
			case 0:
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": "Internal server error",
					"code":  "INTERNAL_ERROR",
				})
			case 1:
				c.JSON(http.StatusServiceUnavailable, gin.H{
					"error": "Service temporarily unavailable",
					"code":  "SERVICE_UNAVAILABLE",
				})
			case 2:
				c.JSON(http.StatusTooManyRequests, gin.H{
					"error":      "Rate limit exceeded",
					"code":       "RATE_LIMIT_EXCEEDED",
					"retryAfter": 60,
				})
			}
			c.Abort()
			return
		}
		c.Next()
	}
}

// Health check endpoint
func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "KRA Mock Server",
		"version": "1.0.0",
		"time":    time.Now().Format(time.RFC3339),
	})
}

// Get server configuration (admin endpoint)
func getConfig(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"port":          *port,
		"delayMin":      *delayMin,
		"delayMax":      *delayMax,
		"errorRate":     *errorRate,
		"enableLogging": *enableLogging,
	})
}
