package ratelimit

import (
	"sync"
	"time"
)

type TokenStore struct {
	mu      sync.RWMutex
	tokens  map[string]*Bucket
}

type Bucket struct {
	Tokens     int
	MaxTokens  int
	RefillRate time.Duration
	LastRefill time.Time
}

func NewTokenStore() *TokenStore {
	return &TokenStore{
		tokens: make(map[string]*Bucket),
	}
}

func (ts *TokenStore) GetBucket(key string, maxTokens int, refillRate time.Duration) *Bucket {
	ts.mu.Lock()
	defer ts.mu.Unlock()

	bucket, ok := ts.tokens[key]
	if !ok {
		bucket = &Bucket{
			Tokens:     maxTokens,
			MaxTokens:  maxTokens,
			RefillRate: refillRate,
			LastRefill: time.Now(),
		}
		ts.tokens[key] = bucket
	}

	now := time.Now()
	elapsed := now.Sub(bucket.LastRefill)
	tokensToAdd := int(elapsed / bucket.RefillRate)
	if tokensToAdd > 0 {
		bucket.Tokens = min(bucket.Tokens+tokensToAdd, bucket.MaxTokens)
		bucket.LastRefill = now
	}

	return bucket
}

func (ts *TokenStore) Consume(key string) bool {
	bucket := ts.GetBucket(key, 10, time.Second)

	ts.mu.Lock()
	defer ts.mu.Unlock()

	if bucket.Tokens > 0 {
		bucket.Tokens--
		return true
	}
	return false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
