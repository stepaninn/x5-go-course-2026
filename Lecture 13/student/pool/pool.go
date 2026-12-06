package pool

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrWorkers = errors.New("workers must be positive")
	ErrQueue   = errors.New("queue size must not be negative")
	ErrHandler = errors.New("handler must not be nil")
)

type Order struct{ ID int }
type Result struct {
	OrderID      int
	Confirmation string
	Err          error
}
type Handler func(context.Context, Order) (string, error)

// Run возвращает результаты в порядке завершения. Ошибка отдельного заказа
// остаётся в Result.Err; отмена всей обработки возвращается вторым значением.
// handle обязан сам реагировать на ctx: пул не может прервать чужую функцию.
func Run(ctx context.Context, workers, queueSize int, orders []Order, handle Handler) ([]Result, error) {
	if workers <= 0 {
		return nil, ErrWorkers
	}
	if queueSize < 0 {
		return nil, ErrQueue
	}
	if handle == nil {
		return nil, ErrHandler
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	jobs := make(chan Order, queueSize)
	results := make(chan Result)

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(jobs)
		for _, order := range orders {
			if ctx.Err() != nil {
				return
			}
			select {
			case <-ctx.Done():
				return
			case jobs <- order:
			}
		}
	}()

	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				if ctx.Err() != nil {
					return
				}
				select {
				case <-ctx.Done():
					return
				case order, ok := <-jobs:
					if !ok || ctx.Err() != nil {
						return
					}
					confirmation, err := handle(ctx, order)
					result := Result{OrderID: order.ID, Confirmation: confirmation, Err: err}

					select {
					case <-ctx.Done():
						return
					case results <- result:
					}
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	out := make([]Result, 0, len(results))
	for result := range results {
		out = append(out, result)
	}

	return out, ctx.Err()
}
