package strategy

import (
	"context"
	"sync"
	"sync/atomic"
)

// Chapter 5 兵势篇：并发编排。
// 善战者，求之于势，不责于人。有界并发、任务分发与结果收集。

// WorkerPool 是有界 worker 池。
type WorkerPool struct {
	tasks chan func()
	wg    sync.WaitGroup // 存活 worker 数
	done  sync.WaitGroup // 已提交任务数
}

// NewPool 创建指定数量的 worker。
func NewPool(ctx context.Context, n int) *WorkerPool {
	if n <= 0 {
		panic("strategy: pool size must be positive")
	}
	p := &WorkerPool{tasks: make(chan func(), n)}
	p.wg.Add(n)
	for i := 0; i < n; i++ {
		go p.worker(ctx)
	}
	return p
}

// worker 处理单个任务。
func (p *WorkerPool) worker(ctx context.Context) {
	defer p.wg.Done()
	for {
		select {
		case task := <-p.tasks:
			task()
			p.done.Done()
		case <-ctx.Done():
			return
		}
	}
}

// Submit 提交任务。
func (p *WorkerPool) Submit(task func()) {
	p.done.Add(1)
	p.tasks <- task
}

// Wait 等待所有已提交任务完成。
func (p *WorkerPool) Wait() {
	p.done.Wait()
}

// Pending 返回待处理任务数。
func (p *WorkerPool) Pending() int {
	return len(p.tasks)
}

// Done 返回已完成任务数。
func (p *WorkerPool) Done() int {
	return cap(p.tasks) - p.Pending()
}

// Result 是任务结果。
type Result struct {
	Value int
	Err   error
}

// Runner 是任务执行器。
type Runner struct {
	mu      sync.Mutex
	results []*Result
}

// NewRunner 创建任务执行器。
func NewRunner() *Runner {
	return &Runner{}
}

// Run 在 pool 上运行 task 并收集结果。
func (r *Runner) Run(ctx context.Context, n int, task func(i int) (*Result, error)) error {
	pool := NewPool(ctx, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		idx := i // 捕获当前迭代索引，避免 goroutine 间共享循环变量
		pool.Submit(func() {
			defer wg.Done()
			if result, err := task(idx); err == nil {
				r.mu.Lock()
				r.results = append(r.results, result)
				r.mu.Unlock()
			}
		})
	}
	pool.Wait()
	wg.Wait()
	return nil
}

// Results 返回收集的结果。
func (r *Runner) Results() []*Result {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]*Result, len(r.results))
	copy(result, r.results)
	return result
}

// PanicValue 捕获 panic 的原子值。
type PanicValue struct {
	v int32
}

// NewPanicValue 创建 panic 捕获器。
func NewPanicValue() *PanicValue {
	return &PanicValue{}
}

// Capture 捕获 panic 并记录错误码。
func (p *PanicValue) Capture(fn func()) {
	defer func() {
		if rec := recover(); rec != nil {
			atomic.StoreInt32(&p.v, 1)
		}
	}()
	fn()
}

// Caught 返回是否捕获到 panic。
func (p *PanicValue) Caught() bool {
	return atomic.LoadInt32(&p.v) == 1
}

// PriorityTask 是带优先级的任务。
type PriorityTask struct {
	Priority int
	Task     func()
}

// PriorityQueue 是简单优先级队列。
type PriorityQueue struct {
	items []*PriorityTask
}

// NewPriorityQueue 创建优先级队列。
func NewPriorityQueue() *PriorityQueue {
	return &PriorityQueue{}
}

// Push 插入任务。
func (p *PriorityQueue) Push(task *PriorityTask) {
	p.items = append(p.items, task)
}

// Pop 弹出最高优先级任务。
func (p *PriorityQueue) Pop() *PriorityTask {
	if len(p.items) == 0 {
		return nil
	}
	best := 0
	for i := 1; i < len(p.items); i++ {
		if p.items[i].Priority > p.items[best].Priority {
			best = i
		}
	}
	task := p.items[best]
	p.items = append(p.items[:best], p.items[best+1:]...)
	return task
}

// Len 返回队列长度。
func (p *PriorityQueue) Len() int {
	return len(p.items)
}

// DoneCallback 是任务完成回调。
type DoneCallback struct {
	mu     sync.Mutex
	count  int
	notify chan struct{}
}

// NewDoneCallback 创建完成通知器。
func NewDoneCallback(count int) *DoneCallback {
	return &DoneCallback{
		count:  count,
		notify: make(chan struct{}),
	}
}

// Done 标记一个任务完成。
func (d *DoneCallback) Done() {
	d.mu.Lock()
	d.count--
	if d.count == 0 {
		close(d.notify)
	}
	d.mu.Unlock()
}

// Wait 等待所有任务完成。
func (d *DoneCallback) Wait() {
	<-d.notify
}
