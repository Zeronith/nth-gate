package ratelimit

import (
	"sync"
	"time"
)

type Limiter struct {
	limit    int
	window   time.Duration
	requests map[string][]time.Time
	mu       sync.Mutex
}

func NewLimiter(requests int, durationInMinute int) *Limiter {
	return &Limiter{
		limit:    requests,
		window:   time.Duration(time.Minute * time.Duration(durationInMinute)),
		requests: map[string][]time.Time{},
		mu:       sync.Mutex{},
	}
}

func (lim *Limiter) Allow(IpAddress string) bool {
	lim.mu.Lock()
	defer lim.mu.Unlock()
	timestamps, _ := lim.requests[IpAddress]
	var recent []time.Time
	for _, v := range timestamps {
		if time.Since(v) <= lim.window {
			recent = append(recent, v)
		}
	}
	if len(recent) >= lim.limit {
		return false
	}
	recent = append(recent, time.Now())
	lim.requests[IpAddress] = recent

	return true
}
