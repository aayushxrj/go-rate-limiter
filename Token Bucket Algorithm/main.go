package main

import "time"

type RateLimiter struct {
	tokens     chan struct{} // Channel to hold tokens
	refillTime time.Duration // Time interval to refill tokens
}

// newRateLimiter creates a new RateLimiter with the specified rate limit and refill time.
func newRateLimiter(rateLimit int, refillTime time.Duration) *RateLimiter {
	rl := &RateLimiter{
		tokens:     make(chan struct{}, rateLimit),
		refillTime: refillTime,
	}

	for range rateLimit {
		rl.tokens <- struct{}{}
	}

	// Start the token refill goroutine if there are tokens to refill
	go rl.startRefill()

	return rl
}

// startRefill starts a goroutine that refills tokens at specified intervals.
func (rl *RateLimiter) startRefill() {
	ticker := time.NewTicker(rl.refillTime)

	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			select {
			case rl.tokens <- struct{}{}:
			default:
			}
		}
	}
	// Simplified version of the above commented code
	// for range ticker.C {
	// 	select {
	// 	case rl.tokens <- struct{}{}:
	// 	default:
	// 	}
	// }
}

// allow checks if a token is available and consumes it if so.
func (rl *RateLimiter) allow() bool {
	select {
	case <-rl.tokens:
		return true
	default:
		return false
	}
}

func main() {

	// allow 5 requests per second
	// refill time is 1 second
	RateLimiter := newRateLimiter(5, time.Second)

	// 6 request are allowed in the first second, and 4 are denied
	// in the next second, 5 are allowed and 5 are denied
	for range 10{
		if RateLimiter.allow() {
			println("Request allowed")
		} else {
			println("Request denied")
		}
		time.Sleep(200 * time.Millisecond)
	}

}
