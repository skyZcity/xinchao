package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xinchao/server-go/pkg/response"
)

// numLockShards is the number of mutex stripes for the visitor map. Sharding
// spreads contention across independent locks so requests from different IPs
// (hashed to different shards) don't block each other.
const numLockShards = 16

type visitor struct {
	count  int
	expiry time.Time
}

type RateLimiter struct {
	mu       []sync.Mutex
	visitors map[string]*visitor
	limit    int
	window   time.Duration
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	mu := make([]sync.Mutex, numLockShards)
	rl := &RateLimiter{
		mu:       mu,
		visitors: make(map[string]*visitor),
		limit:    limit,
		window:   window,
	}
	// Background goroutine that periodically evicts expired visitors so the
	// map doesn't grow unbounded with stale IPs.
	go rl.cleanup()
	return rl
}

// shard returns the lock stripe index for an IP using an inline FNV-32a hash.
// We avoid fnv.New32a() here because the middleware is on the hot path for
// every request — allocating a new hasher per call would generate significant
// GC pressure. FNV-32a is a few integer ops with no heap allocation.
func (rl *RateLimiter) shard(ip string) uint64 {
	var h uint32 = 2166136261
	for i := 0; i < len(ip); i++ {
		h ^= uint32(ip[i])
		h *= 16777619
	}
	return uint64(h) % numLockShards
}

func (rl *RateLimiter) cleanup() {
	for {
		time.Sleep(time.Minute)
		for i := range rl.mu {
			// Collect expired keys under the lock, then delete them all in a
			// single locked pass. The previous implementation re-acquired the
			// lock once per expired key, multiplying lock traffic by the number
			// of evictions.
			rl.mu[i].Lock()
			var expired []string
			now := time.Now()
			for ip, v := range rl.visitors {
				if now.After(v.expiry) {
					expired = append(expired, ip)
				}
			}
			for _, ip := range expired {
				delete(rl.visitors, ip)
			}
			rl.mu[i].Unlock()
		}
	}
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		shard := rl.shard(ip)
		rl.mu[shard].Lock()
		v, exists := rl.visitors[ip]
		if !exists || time.Now().After(v.expiry) {
			rl.visitors[ip] = &visitor{
				count:  1,
				expiry: time.Now().Add(rl.window),
			}
			rl.mu[shard].Unlock()
			c.Next()
			return
		}
		v.count++
		if v.count > rl.limit {
			rl.mu[shard].Unlock()
			response.Error(c, http.StatusTooManyRequests, "rate limit exceeded")
			c.Abort()
			return
		}
		rl.mu[shard].Unlock()
		c.Next()
	}
}
