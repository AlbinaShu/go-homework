package grpcserver

import (
	"context"
	"errors"
	"log"
	"time"

	"go-homework/fintrack/ledger/internal/domain"
	"go-homework/fintrack/ledger/internal/service"
	pb "go-homework/fintrack/ledger/ledger/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	pb.UnimplementedLedgerServiceServer
	service service.LedgerService
}

func New(svc service.LedgerService) *Server {
	return &Server{service: svc}
}

func (s *Server) AddTransaction(
	ctx context.Context,
	req *pb.CreateTransactionRequest,
) (*pb.Transaction, error) {
	tx := requestToTransaction(req)

	if err := tx.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	created, err := s.service.AddTransaction(ctx, tx)
	if err != nil {
		return nil, mapError(err)
	}

	return transactionToProto(created), nil
}

func (s *Server) ListTransactions(
	ctx context.Context,
	_ *emptypb.Empty,
) (*pb.ListTransactionsResponse, error) {
	transactions, err := s.service.ListTransactions(ctx)
	if err != nil {
		return nil, mapError(err)
	}

	result := make([]*pb.Transaction, 0, len(transactions))

	for _, tx := range transactions {
		result = append(result, transactionToProto(tx))
	}

	return &pb.ListTransactionsResponse{
		Transactions: result,
	}, nil
}

func (s *Server) SetBudget(
	ctx context.Context,
	req *pb.CreateBudgetRequest,
) (*pb.Budget, error) {
	budget := domain.Budget{
		Category: req.GetCategory(),
		Limit:    req.GetLimit(),
	}

	if err := budget.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	if err := s.service.SetBudget(ctx, budget); err != nil {
		return nil, mapError(err)
	}

	return budgetToProto(budget), nil
}

func (s *Server) ListBudgets(
	ctx context.Context,
	_ *emptypb.Empty,
) (*pb.ListBudgetsResponse, error) {
	budgets, err := s.service.ListBudgets(ctx)
	if err != nil {
		return nil, mapError(err)
	}

	result := make([]*pb.Budget, 0, len(budgets))

	for _, budget := range budgets {
		result = append(result, budgetToProto(budget))
	}

	return &pb.ListBudgetsResponse{
		Budgets: result,
	}, nil
}

func (s *Server) GetReportSummary(
	ctx context.Context,
	req *pb.ReportSummaryRequest,
) (*pb.ReportSummaryResponse, error) {
	from := req.GetFrom()
	to := req.GetTo()

	fromDate, err := time.Parse("2006-01-02", from)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"from must be in YYYY-MM-DD format",
		)
	}

	toDate, err := time.Parse("2006-01-02", to)
	if err != nil {
		return nil, status.Error(
			codes.InvalidArgument,
			"to must be in YYYY-MM-DD format",
		)
	}

	if fromDate.After(toDate) {
		return nil, status.Error(
			codes.InvalidArgument,
			"from must not be after to",
		)
	}

	report, err := s.service.GetReportSummary(ctx, from, to)
	if err != nil {
		return nil, mapError(err)
	}

	totals := make(map[string]float64)

	for _, item := range report.Items {
		totals[item.Category] = item.Total
	}

	return &pb.ReportSummaryResponse{
		Totals: totals,
	}, nil
}

func (s *Server) BulkImport(
	ctx context.Context,
	req *pb.BulkImportRequest,
) (*pb.BulkImportResponse, error) {
	workers := int(req.GetWorkers())

	if workers < 1 || workers > 32 {
		return nil, status.Error(
			codes.InvalidArgument,
			"workers must be between 1 and 32",
		)
	}

	transactions := make(
		[]domain.Transaction,
		0,
		len(req.GetTransactions()),
	)

	for _, tx := range req.GetTransactions() {
		transactions = append(
			transactions,
			requestToTransaction(tx),
		)
	}

	result, err := s.service.BulkImport(
		ctx,
		transactions,
		workers,
	)

	if err != nil {
		return nil, mapError(err)
	}

	response := &pb.BulkImportResponse{
		Accepted: result.Accepted,
		Rejected: result.Rejected,
		Errors:   make([]*pb.BulkError, 0, len(result.Errors)),
	}

	for _, item := range result.Errors {
		response.Errors = append(
			response.Errors,
			&pb.BulkError{
				Index: int32(item.Index),
				Error: item.Error,
			},
		)
	}

	return response, nil
}

func requestToTransaction(
	req *pb.CreateTransactionRequest,
) domain.Transaction {
	return domain.Transaction{
		Amount:      req.GetAmount(),
		Category:    req.GetCategory(),
		Description: req.GetDescription(),
		Date:        req.GetDate(),
	}
}

func transactionToProto(tx domain.Transaction) *pb.Transaction {
	return &pb.Transaction{
		Id:          int64(tx.ID),
		Amount:      tx.Amount,
		Category:    tx.Category,
		Description: tx.Description,
		Date:        tx.Date,
	}
}

func budgetToProto(budget domain.Budget) *pb.Budget {
	return &pb.Budget{
		Category: budget.Category,
		Limit:    budget.Limit,
	}
}

func mapError(err error) error {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(
			codes.DeadlineExceeded,
			"request timeout",
		)

	case errors.Is(err, context.Canceled):
		return status.Error(
			codes.Canceled,
			"request canceled",
		)

	case errors.Is(err, domain.ErrBudgetExceeded):
		return status.Error(
			codes.FailedPrecondition,
			"budget exceeded",
		)

	default:
		log.Printf("Ledger internal error: %v", err)

		return status.Error(
			codes.Internal,
			"internal server error",
		)
	}
}

func (s *Server) GetReportDetails(
	ctx context.Context,
	req *pb.ReportSummaryRequest,
) (*pb.ReportDetailsResponse, error) {
	from := req.GetFrom()
	to := req.GetTo()

	fromDate, fromErr := time.Parse("2006-01-02", from)
	toDate, toErr := time.Parse("2006-01-02", to)

	if fromErr != nil || toErr != nil || fromDate.After(toDate) {
		return nil, status.Error(codes.InvalidArgument, "invalid date range")
	}

	report, err := s.service.GetReportDetails(ctx, from, to)
	if err != nil {
		return nil, mapError(err)
	}

	response := &pb.ReportDetailsResponse{
		From:       report.From,
		To:         report.To,
		Total:      report.Total,
		Categories: make([]*pb.CategoryReport, 0, len(report.Categories)),
	}

	for _, item := range report.Categories {
		response.Categories = append(response.Categories, &pb.CategoryReport{
			Category:     item.Category,
			Spent:        item.Spent,
			Budget:       item.Budget,
			Remaining:    item.Remaining,
			UsagePercent: item.UsagePercent,
		})
	}

	return response, nil
}
