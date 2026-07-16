package mysql

import "sync"

type SafeSession struct {
    mu     sync.Mutex
    state  map[string]interface{}
    closed bool
}

func (s *SafeSession) Get(key string) interface{} {
    s.mu.RLock()
    defer s.mu.RUnlock()
    if s.closed { return nil }
    return s.state[key]
}

func (s *SafeSession) Set(key string, value interface{}) {
    s.mu.Lock()
    defer s.mu.Unlock()
    if s.state == nil { s.state = make(map[string]interface{}) }
    s.state[key] = value
}

func (s *SafeSession) Close() {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.closed = true
}
