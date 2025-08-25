package main

import (
	"fmt"
	"sync"
	"time"
)

type RateLimiter struct{
	mu sync.Mutex
	count int 
	limit int
	window time.Duration
	resetTime time.Time
}

func newRateLimiter(limit int, window time.Duration) *RateLimiter{
	return &RateLimiter{
		limit: limit,
		window: window,
	}
}

func (rl *RateLimiter) allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	if now.After(rl.resetTime){
		rl.resetTime = now.Add(rl.window)
		rl.count = 0
	}

	if rl.count < rl.limit{
		rl.count++
		return true
	}
	return false
}

func main() {

	rateLimiter := newRateLimiter(5, 2*time.Second)

	// for range 15 {
	// 	if rateLimiter.allow(){
	// 		fmt.Println("Request allowed.")
	// 	} else {
	// 		fmt.Println("Request denied.")
	// 	}
	// 	time.Sleep(200 * time.Millisecond)
	// }

	var wg sync.WaitGroup

	for range 10 {
		wg.Add(1)
		go func() {
			if rateLimiter.allow(){
				fmt.Println("Request allowed.")
			} else {
				fmt.Println("Request denied.")
			}
			time.Sleep(200 * time.Millisecond) // will only allow 5 requests
			wg.Done()
		}()
	}
	wg.Wait()
}