package strategy

import (
	"errors"
	"sync"
	"sync/atomic"
)

// Chapter 7 军争篇：并发竞争。
// 军争之难者，以迂为直，以患为利。Mutex、Atomic 与共享资源的并发安全。

// Store 是并发安全的共享存储。
type Store struct {
	mu      sync.Mutex
	data    map[string]int
	history []string
}

// NewStore 创建共享存储。
func NewStore() *Store {
	return &Store{data: make(map[string]int), history: make([]string, 0)}
}

// Get 获取值。
func (s *Store) Get(key string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	val, ok := s.data[key]
	if !ok {
		return 0, ErrKeyNotFound
	}
	return val, nil
}

// Set 设置值。
func (s *Store) Set(key string, value int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
	s.history = append(s.history, key)
}

// Del 删除键。
func (s *Store) Del(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.data[key]; !ok {
		return ErrKeyNotFound
	}
	delete(s.data, key)
	return nil
}

// Keys 返回所有键。
func (s *Store) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	keys := make([]string, 0, len(s.data))
	for k := range s.data {
		keys = append(keys, k)
	}
	return keys
}

// History 返回最近操作记录。
func (s *Store) History() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]string, len(s.history))
	copy(result, s.history)
	return result
}

// Counter 是并发安全的计数器。
type Counter struct {
	v int64
}

// NewCounter 创建计数器。
func NewCounter() *Counter {
	return &Counter{}
}

// Inc 自增。
func (c *Counter) Inc() {
	atomic.AddInt64(&c.v, 1)
}

// Dec 自减。
func (c *Counter) Dec() {
	atomic.AddInt64(&c.v, -1)
}

// Val 返回当前值。
func (c *Counter) Val() int64 {
	return atomic.LoadInt64(&c.v)
}

// SharedVar 是共享变量，带锁访问。
type SharedVar struct {
	mu   sync.Mutex
	val  int
	want int
}

// NewSharedVar 创建共享变量。
func NewSharedVar() *SharedVar {
	return &SharedVar{}
}

// Set 设置值（带锁）。
func (sv *SharedVar) Set(v int) {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	sv.val = v
}

// Get 获取值（带锁）。
func (sv *SharedVar) Get() int {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	return sv.val
}

// CompareAndSwap 比较并交换。
func (sv *SharedVar) CompareAndSwap(want, v int) bool {
	sv.mu.Lock()
	defer sv.mu.Unlock()
	if sv.val == want {
		sv.val = v
		return true
	}
	return false
}

// CASCounter 是 CAS 计数器。
type CASCounter struct {
	v int64
}

// NewCASCounter 创建 CAS 计数器。
func NewCASCounter() *CASCounter {
	return &CASCounter{}
}

// Inc 自增。
func (c *CASCounter) Inc() {
	for {
		old := atomic.LoadInt64(&c.v)
		if atomic.CompareAndSwapInt64(&c.v, old, old+1) {
			return
		}
	}
}

// Val 返回当前值。
func (c *CASCounter) Val() int64 {
	return atomic.LoadInt64(&c.v)
}

var ErrKeyNotFound = errors.New("strategy: key not found")

// Merge 合并两个 Store。
func Merge(a, b *Store) *Store {
	merged := NewStore()
	for _, key := range a.Keys() {
		val, _ := a.Get(key)
		merged.Set(key, val)
	}
	for _, key := range b.Keys() {
		val, _ := b.Get(key)
		merged.Set(key, val)
	}
	return merged
}

// Snapshot 返回当前数据快照。
func (s *Store) Snapshot() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make(map[string]int, len(s.data))
	for k, v := range s.data {
		result[k] = v
	}
	return result
}

// Reset 重置。
func (s *Store) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = make(map[string]int)
	s.history = make([]string, 0)
}
