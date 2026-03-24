package ratelimit

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Config struct {
	Window         int
	Limit          int
	SecondaryStore SecondaryStorage
}

type Limiter struct {
	cfg    Config
	mu     sync.RWMutex
	counts map[string]*clientWindow
}

type clientWindow struct {
	count     int
	resetTime time.Time
}

type SecondaryStorage interface {
	Get(key string) (string, bool)
	Set(key, value string, ttl time.Duration)
	Delete(key string)
}

func New(cfg Config) *Limiter {
	if cfg.Window == 0 {
		cfg.Window = 60
	}
	if cfg.Limit == 0 {
		cfg.Limit = 100
	}
	return &Limiter{
		cfg:    cfg,
		counts: make(map[string]*clientWindow),
	}
}

func (l *Limiter) key(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		if idx := strings.IndexByte(fwd, ','); idx != -1 {
			return strings.TrimSpace(fwd[:idx])
		}
		return strings.TrimSpace(fwd)
	}
	return r.RemoteAddr
}

func (l *Limiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := l.key(r)
		windowKey := "ratelimit:" + key
		windowSeconds := int64(l.cfg.Window)

		if l.cfg.SecondaryStore != nil {
			l.handleWithSecondaryStore(w, r, next, windowKey, windowSeconds)
			return
		}

		l.handleWithMemory(w, r, next, key, windowKey, windowSeconds)
	})
}

func (l *Limiter) handleWithSecondaryStore(w http.ResponseWriter, r *http.Request, next http.Handler, windowKey string, windowSeconds int64) {
	now := time.Now()
	expireAt := now.Add(time.Duration(windowSeconds) * time.Second).Unix()

	val, found := l.cfg.SecondaryStore.Get(windowKey)
	if !found {
		encoded := encodeWindow(1, expireAt)
		l.cfg.SecondaryStore.Set(windowKey, encoded, time.Duration(windowSeconds)*time.Second)
		next.ServeHTTP(w, r)
		return
	}

	cw, err := decodeWindow(val)
	if err != nil || now.Unix() > cw.ResetTime {
		encoded := encodeWindow(1, expireAt)
		l.cfg.SecondaryStore.Set(windowKey, encoded, time.Duration(windowSeconds)*time.Second)
		next.ServeHTTP(w, r)
		return
	}

	if cw.Count >= l.cfg.Limit {
		w.Header().Set("Content-Type", "application/json")
		http.Error(w, `{"error":"too many requests"}`, http.StatusTooManyRequests)
		return
	}

	cw.Count++
	encoded := encodeWindow(cw.Count, cw.ResetTime)
	l.cfg.SecondaryStore.Set(windowKey, encoded, time.Duration(windowSeconds)*time.Second)

	next.ServeHTTP(w, r)
}

func (l *Limiter) handleWithMemory(w http.ResponseWriter, r *http.Request, next http.Handler, key, windowKey string, windowSeconds int64) {
	l.mu.Lock()
	now := time.Now()

	cw, exists := l.counts[key]
	if !exists || now.After(cw.resetTime) {
		l.counts[key] = &clientWindow{
			count:     1,
			resetTime: now.Add(time.Duration(windowSeconds) * time.Second),
		}
		l.mu.Unlock()
		next.ServeHTTP(w, r)
		return
	}

	if cw.count >= l.cfg.Limit {
		l.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		http.Error(w, `{"error":"too many requests"}`, http.StatusTooManyRequests)
		return
	}

	cw.count++
	l.mu.Unlock()

	next.ServeHTTP(w, r)
}

type windowData struct {
	Count     int   `json:"c"`
	ResetTime int64 `json:"t"`
}

func encodeWindow(count int, resetTime int64) string {
	data := windowData{Count: count, ResetTime: resetTime}
	b, _ := json.Marshal(data)
	return string(b)
}

func decodeWindow(s string) (*windowData, error) {
	var data windowData
	if err := json.Unmarshal([]byte(s), &data); err != nil {
		return nil, err
	}
	return &data, nil
}
