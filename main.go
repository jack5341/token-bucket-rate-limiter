package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"
)

type RateLimiter struct {
	mu       sync.Mutex
	tokens   int
	fillRate int
	capacity int
	lastFill time.Time
}

type LimiterManager struct {
	limiters sync.Map
	fillRate int
	capacity int
}

func main() {
	fillRate, err := strconv.Atoi(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	capacity, err := strconv.Atoi(os.Args[2])
	if err != nil {
		log.Fatal(err)
	}

	manager := &LimiterManager{
		fillRate: fillRate,
		capacity: capacity,
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		userID := r.RemoteAddr

		limiter := manager.getLimiter(userID)

		if !limiter.Consume() {
			log.Println("Too many requests from", userID)
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}

		log.Println("Request allowed for", userID)
		w.WriteHeader(http.StatusOK)
	})

	log.Println("Server started on port 8080")
	panic(http.ListenAndServe(":8080", nil))
}

func (m *LimiterManager) getLimiter(userID string) *RateLimiter {
	if value, ok := m.limiters.Load(userID); ok {
		return value.(*RateLimiter)
	}

	newLimiter := &RateLimiter{
		tokens:   m.capacity,
		fillRate: m.fillRate,
		capacity: m.capacity,
		lastFill: time.Now(),
	}

	actual, loaded := m.limiters.LoadOrStore(userID, newLimiter)
	if loaded {
		return actual.(*RateLimiter)
	}
	return newLimiter
}

func (r *RateLimiter) Consume() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.Refill()

	if r.tokens >= 1 {
		r.tokens--
		return true
	}

	return false
}

func (r *RateLimiter) Refill() {
	elapsed := time.Since(r.lastFill)
	newTokens := int(elapsed.Seconds() * float64(r.fillRate))

	r.tokens += newTokens
	if r.tokens > r.capacity {
		r.tokens = r.capacity
	}

	r.lastFill = time.Now()
}
