// Package worker содержит пул воркеров для параллельной обработки задач.
package worker

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"

	"github.com/alexander-pogorelov/go-basic-homeworks/internal/model"
)

// TaskTimeout — лимит времени на обработку одной задачи.
const TaskTimeout = 5 * time.Second

// Pool — пул воркеров для параллельной обработки задач.
type Pool struct {
	workersCount int
	jobs         chan model.Task
	results      chan model.Task
	done         chan struct{}
	wg           sync.WaitGroup

	submitted int64
	processed int64
	timedOut  int64
}

// NewPool создаёт новый пул воркеров.
func NewPool(workersCount, bufferSize int) *Pool {
	return &Pool{
		workersCount: workersCount,
		jobs:         make(chan model.Task, bufferSize),
		results:      make(chan model.Task, bufferSize),
		done:         make(chan struct{}),
	}
}

// Start запускает пул воркеров.
func (p *Pool) Start(ctx context.Context) {
	p.wg.Add(p.workersCount)
	for i := 0; i < p.workersCount; i++ {
		go p.worker(ctx)
	}

	go func() {
		p.wg.Wait()
		close(p.results)
		close(p.done)
	}()
}

// worker — горутина-воркер.
func (p *Pool) worker(ctx context.Context) {
	defer p.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return

		case task, ok := <-p.jobs:
			if !ok {
				return
			}
			p.processTask(ctx, task)
		}
	}
}

func (p *Pool) processTask(ctx context.Context, task model.Task) {
	taskCtx, cancel := context.WithTimeout(ctx, TaskTimeout)
	defer cancel()

	duration := time.Duration(1+rand.Intn(10)) * time.Second
	time.Sleep(duration)

	select {
	case <-taskCtx.Done():
		if errors.Is(taskCtx.Err(), context.DeadlineExceeded) {
			atomic.AddInt64(&p.timedOut, 1)
			fmt.Printf("Таймаут: задача id=%d (%q) не уложилась в %v\n",
				task.ID(), task.Title(), TaskTimeout)
		}
		return

	default:
		_ = task.Update(task.Title(), "завершена")
		atomic.AddInt64(&p.processed, 1)

		select {
		case p.results <- task:
		case <-ctx.Done():
		}
	}
}

// Submit отправляет задачу в канал для обработки.
func (p *Pool) Submit(task model.Task) {
	atomic.AddInt64(&p.submitted, 1)
	p.jobs <- task
}

// CloseJobs закрывает канал задач — воркеры дочитают остаток и завершатся.
func (p *Pool) CloseJobs() {
	close(p.jobs)
}

// ResultChannel возвращает канал результатов для чтения.
func (p *Pool) ResultChannel() <-chan model.Task {
	return p.results
}

// DoneChannel возвращает канал, который закроется после завершения всех воркеров.
func (p *Pool) DoneChannel() <-chan struct{} {
	return p.done
}

// Wait блокируется до полного завершения работы пула.
func (p *Pool) Wait() {
	<-p.done
}

// Stats возвращает текущую статистику обработки.
func (p *Pool) Stats() (submitted, processed, timedOut int64) {
	return atomic.LoadInt64(&p.submitted),
		atomic.LoadInt64(&p.processed),
		atomic.LoadInt64(&p.timedOut)
}
