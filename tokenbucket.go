package main

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"strconv"
	"sync"
	"time"

	"net/http"
	_ "net/http/pprof"
)

// token bucket rate limit

type RateInfo struct {
	refillRate int
	available  int
	maxReq     int
	lastTime   time.Time
	mu         sync.Mutex
}

func New(refillRate, available, maxReq int, lastTime time.Time) *RateInfo {
	return &RateInfo{
		refillRate: refillRate,
		available:  available,
		maxReq:     maxReq,
		lastTime:   lastTime,
		mu:         sync.Mutex{},
	}
}

func (rate *RateInfo) getAvailable() {
	fmt.Println("Available tokens: ", rate.available)
}

type request struct {
	user_id string
}

func (rate *RateInfo) allow(req request) bool {

	rate.mu.Lock()
	defer rate.mu.Unlock()
	refillValue := math.Abs(time.Since(rate.lastTime).Seconds() * float64(rate.refillRate))
	rate.available = int(math.Min(float64(rate.maxReq), float64(rate.available)+float64(refillValue)))
	rate.lastTime = time.Now()
	if rate.available >= 1 {
		rate.available -= 1
		fmt.Println("Request Allowed for the userId " + req.user_id)
		rate.getAvailable()
		return true
	}
	return false
}

func TokenBucketRaterLimiter() {
	// make 10000 rquests
	rateLimiter := New(2, 100, 100, time.Now())
	wg := sync.WaitGroup{}
	timer := time.NewTicker(time.Second * 1)
	defer timer.Stop()
	go func() {
		wg.Add(1)
		// Run on a separate port for internal debugging
		log.Println(http.ListenAndServe("localhost:6060", nil))
		wg.Done()
	}()
	go func() {
		for {
			select {
			case t := <-timer.C:
				fmt.Println("Tick at", t.Format("15:04:05"))
			}
		}
	}()
	for i := range 100 {
		wg.Add(1)
		go func() {
			time.Sleep(time.Duration(rand.Intn(5)) * time.Second)
			rateLimiter.allow(request{user_id: strconv.Itoa(i)})
			wg.Done()
		}()
	}
	wg.Wait()
	fmt.Println("Hello, World!")
}
