package service

import (
	"context"
	"testing"

	"go-homework/fintrack/ledger/internal/domain"
)

type detailsReportRepo struct {
	totals map[string]float64
}

func (r *detailsReportRepo) Categories(
	ctx context.Context,
	from, to string,
) ([]string, error) {
	categories := make([]string, 0, len(r.totals))

	for category := range r.totals {
		categories = append(categories, category)
	}

	return categories, nil
}

func (r *detailsReportRepo) SumByCategoryAndPeriod(
	ctx context.Context,
	category, from, to string,
) (float64, error) {
	return r.totals[category], nil
}

func TestGetReportDetails(t *testing.T) {
	tests := []struct {
		name      string
		totals    map[string]float64
		total     float64
		spent     float64
		remaining float64
		usage     float64
		count     int
	}{
		{
			name: "expenses with budget",
			totals: map[string]float64{
				"Food":      1500,
				"Transport": 300,
			},
			total:     1800,
			spent:     1500,
			remaining: 5500,
			usage:     21.43,
			count:     2,
		},
		{
			name:      "no expenses",
			totals:    map[string]float64{},
			total:     0,
			spent:     0,
			remaining: 7000,
			usage:     0,
			count:     1,
		},
		{
			name:      "full budget usage",
			totals:    map[string]float64{"Food": 7000},
			total:     7000,
			spent:     7000,
			remaining: 0,
			usage:     100,
			count:     1,
		},
		{
			name:      "exceeded budget",
			totals:    map[string]float64{"Food": 8400},
			total:     8400,
			spent:     8400,
			remaining: -1400,
			usage:     120,
			count:     1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			budgets := &budgetRepo{}
			reports := &detailsReportRepo{totals: tt.totals}

			svc := newTestService(budgets, nil, reports, nil)

			err := svc.SetBudget(ctx, domain.Budget{
				Category: "Food",
				Limit:    7000,
			})

			if err != nil {
				t.Fatal(err)
			}

			report, err := svc.GetReportDetails(
				ctx,
				"2026-12-01",
				"2026-12-31",
			)

			if err != nil {
				t.Fatal(err)
			}

			if report.Total != tt.total {
				t.Fatalf("unexpected total: %v", report.Total)
			}

			if len(report.Categories) != tt.count {
				t.Fatalf("unexpected categories: %v", report.Categories)
			}

			food := report.Categories[0]

			if food.Category != "Food" || food.Spent != tt.spent {
				t.Fatalf("unexpected category: %+v", food)
			}

			if food.Budget == nil || *food.Budget != 7000 {
				t.Fatal("invalid budget")
			}

			if food.Remaining == nil || *food.Remaining != tt.remaining {
				t.Fatal("invalid remaining amount")
			}

			if food.UsagePercent == nil || *food.UsagePercent != tt.usage {
				t.Fatal("invalid usage percent")
			}

			if tt.count == 2 {
				transport := report.Categories[1]

				if transport.Category != "Transport" ||
					transport.Spent != 300 {
					t.Fatal("invalid transport expenses")
				}

				if transport.Budget != nil ||
					transport.Remaining != nil ||
					transport.UsagePercent != nil {
					t.Fatal("unexpected budget")
				}
			}
		})
	}
}
