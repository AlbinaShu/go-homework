package service

import (
	"context"
	"math"
	"sort"

	"go-homework/fintrack/ledger/internal/domain"
)

func (s *Service) GetReportDetails(
	ctx context.Context,
	from, to string,
) (domain.ReportDetails, error) {
	summary, err := s.GetReportSummary(ctx, from, to)
	if err != nil {
		return domain.ReportDetails{}, err
	}

	budgets, err := s.ListBudgets(ctx)
	if err != nil {
		return domain.ReportDetails{}, err
	}

	categories := make(map[string]domain.CategoryReport)

	result := domain.ReportDetails{
		From:       from,
		To:         to,
		Categories: make([]domain.CategoryReport, 0),
	}

	for _, item := range summary.Items {
		categories[item.Category] = domain.CategoryReport{
			Category: item.Category,
			Spent:    item.Total,
		}

		result.Total += item.Total
	}

	for _, budget := range budgets {
		item := categories[budget.Category]
		item.Category = budget.Category

		limit := budget.Limit
		remaining := limit - item.Spent
		usage := math.Round(item.Spent/limit*10000) / 100

		item.Budget = &limit
		item.Remaining = &remaining
		item.UsagePercent = &usage

		categories[budget.Category] = item
	}

	for _, item := range categories {
		result.Categories = append(result.Categories, item)
	}

	sort.Slice(result.Categories, func(i, j int) bool {
		return result.Categories[i].Category <
			result.Categories[j].Category
	})

	return result, ctx.Err()
}
