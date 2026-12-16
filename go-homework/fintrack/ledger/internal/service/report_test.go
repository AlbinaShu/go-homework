package service

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

type testReportRepo struct {
	delay    time.Duration
	active   atomic.Int32
	parallel atomic.Bool
}

func (r *testReportRepo) Categories(
	ctx context.Context, from, to string,
) ([]string, error) {
	return []string{"Food", "Transport", "Clothes"}, nil
}

func (r *testReportRepo) SumByCategoryAndPeriod(
	ctx context.Context, category, from, to string,
) (float64, error) {
	if r.active.Add(1) > 1 {
		r.parallel.Store(true)
	}
	defer r.active.Add(-1)

	timer := time.NewTimer(r.delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case <-timer.C:
	}

	totals := map[string]float64{
		"Food":      1000,
		"Transport": 500,
		"Clothes":   2000,
	}

	return totals[category], nil
}

func TestReportParallel(t *testing.T) {
	repo := &testReportRepo{
		delay: 500 * time.Millisecond,
	}

	svc := newTestService(nil, nil, repo, nil)

	report, err := svc.GetReportSummary(
		context.Background(),
		"2026-12-01",
		"2026-12-31",
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(report.Items) != 3 {
		t.Fatalf("expected 3 categories, got %d", len(report.Items))
	}

	expected := map[string]float64{
		"Food":      1000,
		"Transport": 500,
		"Clothes":   2000,
	}

	for _, item := range report.Items {
		if item.Total != expected[item.Category] {
			t.Errorf("unexpected total: %+v", item)
		}
	}

	if !repo.parallel.Load() {
		t.Fatal("report was not calculated in parallel")
	}

	if repo.active.Load() != 0 {
		t.Fatal("report workers are still running")
	}
}

func TestReportTimeout(t *testing.T) {
	repo := &testReportRepo{
		delay: 2 * time.Second,
	}

	svc := newTestService(nil, nil, repo, nil)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		50*time.Millisecond,
	)
	defer cancel()

	_, err := svc.GetReportSummary(
		ctx,
		"2026-12-01",
		"2026-12-31",
	)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}

	if repo.active.Load() != 0 {
		t.Fatal("workers did not stop after cancellation")
	}
}

func TestReportInvalidPeriod(t *testing.T) {
	svc := newTestService(nil, nil, nil, nil)

	cases := []struct {
		from string
		to   string
	}{
		{"invalid", "2026-12-31"},
		{"2026-12-01", "invalid"},
		{"2026-12-31", "2026-12-01"},
	}

	for _, tc := range cases {
		_, err := svc.GetReportSummary(
			context.Background(), tc.from, tc.to,
		)

		if err == nil {
			t.Errorf("expected error for %s - %s", tc.from, tc.to)
		}
	}
}
