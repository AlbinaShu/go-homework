package service

import (
	"context"
	"testing"

	"go-homework/fintrack/ledger/internal/domain"
)

type testBudgetCache struct {
	domain.Cache
	budgets []domain.Budget
	hits    int
	misses  int
}

func (c *testBudgetCache) GetBudgets(ctx context.Context) ([]domain.Budget, bool) {
	if c.budgets == nil {
		c.misses++
		return nil, false
	}

	c.hits++
	return c.budgets, true
}

func (c *testBudgetCache) SetBudgets(ctx context.Context, budgets []domain.Budget) {
	c.budgets = budgets
}

func (c *testBudgetCache) DeleteBudgets(ctx context.Context) {
	c.budgets = nil
}

func TestBudgetCache(t *testing.T) {
	ctx := context.Background()
	repo := &budgetRepo{}
	cache := &testBudgetCache{}
	svc := New(repo, nil, nil, cache)

	if err := svc.SetBudget(ctx, domain.Budget{
		Category: "Food",
		Limit:    5000,
	}); err != nil {
		t.Fatal(err)
	}

	for i := 0; i < 2; i++ {
		budgets, err := svc.ListBudgets(ctx)
		if err != nil {
			t.Fatal(err)
		}

		if len(budgets) != 1 || budgets[0].Limit != 5000 {
			t.Fatalf("unexpected budgets: %v", budgets)
		}
	}

	if cache.misses != 1 || cache.hits != 1 {
		t.Fatalf("hits: %d, misses: %d", cache.hits, cache.misses)
	}

	if err := svc.SetBudget(ctx, domain.Budget{
		Category: "Food",
		Limit:    7000,
	}); err != nil {
		t.Fatal(err)
	}

	if cache.budgets != nil {
		t.Fatal("cache was not invalidated")
	}

	budgets, err := svc.ListBudgets(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if len(budgets) != 1 || budgets[0].Limit != 7000 {
		t.Fatalf("unexpected budgets: %v", budgets)
	}

	if cache.misses != 2 {
		t.Fatalf("expected 2 misses, got %d", cache.misses)
	}
}
