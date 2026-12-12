package service

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"

	"go-homework/fintrack/ledger/internal/domain"
)

type importJob struct {
	index       int
	transaction domain.Transaction
}

type importResult struct {
	index int
	err   error
}

func (s *Service) BulkImport(
	ctx context.Context,
	transactions []domain.Transaction,
	workers int,
) (domain.BulkResult, error) {
	summary := domain.BulkResult{
		Errors: []domain.BulkError{},
	}

	if workers < 1 || workers > 32 {
		return summary, fmt.Errorf("workers must be between 1 and 32")
	}

	jobs := make(chan importJob)
	results := make(chan importResult)

	var wg sync.WaitGroup

	var accepted int64
	var rejected int64

	collectorDone := make(chan struct{})
	producerDone := make(chan struct{})

	// Коллектор результатов.
	go func() {
		defer close(collectorDone)

		for result := range results {
			if result.err != nil {
				atomic.AddInt64(&rejected, 1)

				summary.Errors = append(
					summary.Errors,
					domain.BulkError{
						Index: result.index,
						Error: result.err.Error(),
					},
				)
			} else {
				atomic.AddInt64(&accepted, 1)
			}
		}
	}()

	// Запуск пула воркеров.
	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for {
				select {
				case <-ctx.Done():
					return

				case job, ok := <-jobs:
					if !ok {
						return
					}

					if ctx.Err() != nil {
						return
					}

					_, err := s.AddTransaction(
						ctx, job.transaction,
					)

					// Коллектор работает до закрытия results,
					// поэтому сохраняем итог начатой операции
					// даже при отмене запроса.
					results <- importResult{
						index: job.index,
						err:   err,
					}
				}
			}
		}()
	}

	// Отправка заданий.
	go func() {
		defer close(producerDone)
		defer close(jobs)

		for index, transaction := range transactions {
			select {
			case <-ctx.Done():
				return

			case jobs <- importJob{
				index:       index,
				transaction: transaction,
			}:
			}
		}
	}()

	// Ожидаем завершения всех участников конвейера.
	wg.Wait()
	<-producerDone

	close(results)
	<-collectorDone

	summary.Accepted = atomic.LoadInt64(&accepted)
	summary.Rejected = atomic.LoadInt64(&rejected)

	sort.Slice(summary.Errors, func(i, j int) bool {
		return summary.Errors[i].Index < summary.Errors[j].Index
	})

	return summary, ctx.Err()
}
