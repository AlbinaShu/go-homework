package service

import (
	"context"
	"testing"

	"go-homework/fintrack/ledger/internal/domain"
)

type testBudgetCache struct {
	domain.Cache
	budgets map[int64][]domain.Budget
	hits    int
	misses  int
}

func (c *testBudgetCache) GetBudgets(
	_ context.Context,
	version int64,
) ([]domain.Budget, bool) {
	budgets, ok := c.budgets[version]

	if !ok {
		c.misses++
		return nil, false
	}

	c.hits++
	return budgets, true
}

func (c *testBudgetCache) SetBudgets(
	_ context.Context,
	version int64,
	budgets []domain.Budget,
) {
	c.budgets[version] = budgets
}

func TestBudgetCache(t *testing.T) {
	ctx := context.Background()
	repo := &budgetRepo{}
	cache := &testBudgetCache{budgets: make(map[int64][]domain.Budget)}
	svc := newTestService(repo, nil, nil, cache)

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

	if len(cache.budgets[1]) != 1 || cache.budgets[1][0].Limit != 5000 {
		t.Fatal("previous version was overwritten")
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
