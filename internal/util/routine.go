package util

import (
	"context"
	"log"
	"sync"
)

type ConcurrentRunner[T any] interface {
	Run(ctx context.Context, input []T) error
}

func NewConcurrentRunner[T any](taskName string, concurrency int, runner func(ctx context.Context, item T) error) ConcurrentRunner[T] {
	return &concurrentJob[T]{
		concurrency: concurrency,
		runner:      runner,
		taskName:    taskName,
	}
}

type concurrentJob[T any] struct {
	concurrency int
	runner      func(ctx context.Context, item T) error
	taskName    string
}

func (j *concurrentJob[T]) Run(ctx context.Context, input []T) error {
	c := make(chan T, len(input))
	for _, item := range input {
		c <- item
	}
	close(c)
	wg := sync.WaitGroup{}

	for i := 0; i < j.concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					log.Fatalf("[Job: %s] panic: %v", j.taskName, r)
				}
			}()
			for item := range c {
				if err := j.runner(ctx, item); err != nil {
					log.Fatalf("[Job: %s] error: %v", j.taskName, err)
				}
			}
		}()
	}

	wg.Wait()
	return nil
}
