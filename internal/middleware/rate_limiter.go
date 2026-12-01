package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type clientLimiter struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type RateLimiter struct {
	mu          sync.Mutex
	clients     map[string]*clientLimiter
	requestRate rate.Limit
	burst       int
	lastCleanup time.Time
}

func NewRateLimiter(requestRate float64, burst int) gin.HandlerFunc {
	limiter := &RateLimiter{
		clients:     make(map[string]*clientLimiter),
		requestRate: rate.Limit(requestRate),
		burst:       burst,
		lastCleanup: time.Now(),
	}

	return limiter.Middleware()
}

func (r *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		r.mu.Lock()

		client, exists := r.clients[ip]

		if !exists {
			client = &clientLimiter{
				limiter: rate.NewLimiter(r.requestRate, r.burst),
			}

			r.clients[ip] = client
		}

		client.lastSeen = now

		if now.Sub(r.lastCleanup) > 10*time.Minute {
			for ip, client := range r.clients {
				if now.Sub(client.lastSeen) > 15*time.Minute {
					delete(r.clients, ip)
				}
			}

			r.lastCleanup = now
		}

		allowed := client.limiter.Allow()

		r.mu.Unlock()

		if !allowed {
			c.AbortWithStatusJSON(429, gin.H{
				"success": false,
				"message": "too many requests",
			})
			return
		}

		c.Next()
	}
}
