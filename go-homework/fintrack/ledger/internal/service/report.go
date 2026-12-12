package service

import (
	"context"
	"log"
	"sync"
	"time"

	"go-homework/fintrack/ledger/internal/domain"
)

func (s *Service) calculateReport(
	ctx context.Context, from, to string,
) ([]domain.ReportItem, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	heartbeatDone := make(chan struct{})
	heartbeatStopped := make(chan struct{})

	go func() {
		defer close(heartbeatStopped)

		ticker := time.NewTicker(400 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				log.Println("report calculation in progress")
			case <-heartbeatDone:
				return
			case <-ctx.Done():
				return
			}
		}
	}()

	defer func() {
		close(heartbeatDone)
		<-heartbeatStopped
	}()

	categories, err := s.reports.Categories(ctx, from, to)
	if err != nil {
		return nil, err
	}

	items := make([]domain.ReportItem, len(categories))
	errs := make([]error, len(categories))

	var wg sync.WaitGroup

	for i, category := range categories {
		wg.Add(1)

		go func(index int, category string) {
			defer wg.Done()

			total, err := s.reports.SumByCategoryAndPeriod(
				ctx, category, from, to,
			)

			if err != nil {
				errs[index] = err
				return
			}

			items[index] = domain.ReportItem{
				Category: category,
				Total:    total,
			}
		}(i, category)
	}

	wg.Wait()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	for _, err := range errs {
		if err != nil {
			return nil, err
		}
	}

	return items, nil
}
