package service

import (
	"context"
	"sync"

	"go-homework/fintrack/ledger/internal/domain"
)

func (s *Service) calculateReport(
	ctx context.Context, from, to string,
) ([]domain.ReportItem, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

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
