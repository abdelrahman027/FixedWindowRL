package main

import (
	"fmt"
	"sync"
	"time"
)

type rateLimiter struct {
	mu        sync.Mutex
	count     int
	limit     int
	window    time.Duration
	resetTime time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	r1 := rateLimiter{limit: limit, window: window}
	return &r1
}

func (r1 *rateLimiter) allow() bool {
	r1.mu.Lock()
	defer r1.mu.Unlock()
	now := time.Now()

	if now.After(r1.resetTime) {
		r1.resetTime = now.Add(r1.window)
		r1.count = 0
	}
	if r1.count < r1.limit {
		r1.count++
		return true
	} else {

		return false
	}
}
func main() {

	r1 := newRateLimiter(5, time.Second)

	for range 10 {

		if r1.allow() {
			fmt.Println("Access Allowed")
		} else {
			fmt.Println("Access Denied")
		}
		time.Sleep(100 * time.Millisecond)
	}

}
