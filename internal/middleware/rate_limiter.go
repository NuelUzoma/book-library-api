package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// Client represents a rate-limited client
type Client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// RateLimiter creates a rate limiting middleware
func RateLimiter() gin.HandlerFunc {
	clients := make(map[string]*Client)
	mu := &sync.RWMutex{}

	// Clean up old clients every minute
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			<-ticker.C
			mu.Lock()
			for ip, client := range clients {
				if time.Since(client.lastSeen) > time.Hour {
					delete(clients, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return func(c *gin.Context) {
		ip := c.ClientIP()

		mu.Lock()
		if _, exists := clients[ip]; !exists {
			// Allow 100 requests per minute per IP
			clients[ip] = &Client{
				limiter:  rate.NewLimiter(rate.Every(time.Minute/100), 100),
				lastSeen: time.Now(),
			}
		}
		clients[ip].lastSeen = time.Now()
		mu.Unlock()

		mu.RLock()
		limiter := clients[ip].limiter
		mu.RUnlock()

		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "Rate limit exceeded. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}