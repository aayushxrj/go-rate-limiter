package main

import (
	"fmt"
	"sync"
	"time"
)

type LeakyBucket struct {
	capacity int
	leakRate time.Duration
	tokens int 
	lastLeak time.Time
	mu sync.Mutex
}

func newLeakyBucket (capacity int, leakRate time.Duration) *LeakyBucket {
	return &LeakyBucket{
		capacity: capacity,
		leakRate: leakRate,
		tokens: capacity,
		lastLeak: time.Now(),
	}
}

// allow checks if a token is available and consumes it if so.
func (lb *LeakyBucket) allow() bool{
	lb.mu.Lock()
	defer lb.mu.Unlock()

	// Calculate the number of tokens to add based on elapsed time
	now := time.Now()
	elapsedTime := now.Sub(lb.lastLeak)

	
	tokensToAdd := int(elapsedTime / lb.leakRate)
	lb.tokens += tokensToAdd

	if lb.tokens > lb.capacity{
		lb.tokens = lb.capacity
	}

	// Update the last leak time
	lb.lastLeak = lb.lastLeak.Add(time.Duration(tokensToAdd) * lb.leakRate)

	if lb.tokens > 0{
		lb.tokens--
		return true
	}

	return false
}

func main() {
	// Initialize a Leaky Bucket rate limiter with a capacity of 5 tokens 
	// and a leak rate of 500 milliseconds
	leakyBucketInst := newLeakyBucket(5, 500 * time.Millisecond)


	// for range 10{
	// 	if leakyBucketInst.allow(){
	// 		fmt.Println("Request allowed.")
	// 	} else{
	// 		fmt.Println("XXX-----Request denied.")
	// 	}
	// 	time.Sleep(200 * time.Millisecond)
	// }

	var wg sync.WaitGroup

	for range 10{
		wg.Add(1) // can simplify by using wg.Go(func() { ... })
		go func(){
			defer wg.Done()
			if leakyBucketInst.allow(){
				fmt.Println("Request allowed.")
			} else{
				fmt.Println("XXX-----Request denied.")
			}
			time.Sleep(200 * time.Millisecond)
		}()
	}
	wg.Wait()
}