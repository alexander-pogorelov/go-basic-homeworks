// Package worker содержит пул воркеров для параллельной обработки задач.
package worker

import (
	"math/rand"
	"sync"
	"time"

	"github.com/alexander-pogorelov/go-basic-homeworks/internal/model"
)

// Pool — пул воркеров для параллельной обработки задач.
type Pool struct {
	workersCount int
	jobs         chan model.Task
	results      chan model.Task
	done         chan struct{}
	wg           sync.WaitGroup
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

// Start запускает воркеров и фоновую горутину, которая закроет results и done
func (p *Pool) Start() {
	p.wg.Add(p.workersCount)
	for i := 0; i < p.workersCount; i++ {
		go p.worker()
	}

	go func() {
		p.wg.Wait()
		close(p.results)
		close(p.done)
	}()
}

// worker — горутина-воркер.
func (p *Pool) worker() {
	defer p.wg.Done()

	for task := range p.jobs {
		duration := time.Duration(1+rand.Intn(3)) * time.Second
		time.Sleep(duration)

		_ = task.Update(task.Title(), "завершена")

		p.results <- task
	}
}

// Submit отправляет задачу в канал для обработки.
func (p *Pool) Submit(task model.Task) {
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
