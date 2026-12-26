package middleware

import (
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	dto "github.com/lemondseven/girl-band-oshi-server/internal/dto/common"
)

func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	hits := map[string]int{}
	resetAt := time.Now().Add(window)

	return func(ctx *gin.Context) {
		ip := ctx.ClientIP()

		mu.Lock()
		now := time.Now()
		if now.After(resetAt) {
			clear(hits)
			resetAt = now.Add(window)
		}
		hits[ip]++
		blocked := hits[ip] > limit
		retryAfter := int(resetAt.Sub(now).Seconds()) + 1
		mu.Unlock()

		if blocked {
			ctx.Header("Retry-After", strconv.Itoa(retryAfter))
			ctx.AbortWithStatusJSON(http.StatusTooManyRequests, &dto.ResponseError[any]{
				Code: http.StatusTooManyRequests, Message: "too many requests, try again later",
			})
			return
		}
		ctx.Next()
	}
}
