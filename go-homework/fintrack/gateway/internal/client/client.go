package client

import (
	"context"

	pb "go-homework/fintrack/gateway/ledger/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"
)

type LedgerService interface {
	AddTransaction(context.Context, Transaction) (Transaction, error)
	ListTransactions(context.Context) ([]Transaction, error)
	SetBudget(context.Context, Budget) error
	ListBudgets(context.Context) ([]Budget, error)
	GetReportSummary(context.Context, string, string) (ReportSummary, error)
	GetReportDetails(context.Context, string, string) (ReportDetails, error)
	BulkImport(context.Context, []Transaction, int) (BulkResult, error)
}

type Client struct {
	conn *grpc.ClientConn
	rpc  pb.LedgerServiceClient
}

func New(addr string) (*Client, error) {
	conn, err := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		return nil, err
	}

	return &Client{
		conn: conn,
		rpc:  pb.NewLedgerServiceClient(conn),
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) AddTransaction(
	ctx context.Context,
	tx Transaction,
) (Transaction, error) {
	result, err := c.rpc.AddTransaction(
		ctx,
		transactionToRequest(tx),
	)

	if err != nil {
		return Transaction{}, err
	}

	return transactionFromProto(result), nil
}

func (c *Client) ListTransactions(
	ctx context.Context,
) ([]Transaction, error) {
	result, err := c.rpc.ListTransactions(
		ctx,
		&emptypb.Empty{},
	)

	if err != nil {
		return nil, err
	}

	transactions := make(
		[]Transaction, 0, len(result.GetTransactions()),
	)

	for _, tx := range result.GetTransactions() {
		transactions = append(
			transactions,
			transactionFromProto(tx),
		)
	}

	return transactions, nil
}

func (c *Client) SetBudget(
	ctx context.Context,
	budget Budget,
) error {
	_, err := c.rpc.SetBudget(
		ctx,
		&pb.CreateBudgetRequest{
			Category: budget.Category,
			Limit:    budget.Limit,
		},
	)

	return err
}

func (c *Client) ListBudgets(
	ctx context.Context,
) ([]Budget, error) {
	result, err := c.rpc.ListBudgets(
		ctx,
		&emptypb.Empty{},
	)

	if err != nil {
		return nil, err
	}

	budgets := make([]Budget, 0, len(result.GetBudgets()))

	for _, budget := range result.GetBudgets() {
		budgets = append(budgets, Budget{
			Category: budget.GetCategory(),
			Limit:    budget.GetLimit(),
		})
	}

	return budgets, nil
}

func (c *Client) GetReportSummary(
	ctx context.Context,
	from string,
	to string,
) (ReportSummary, error) {
	result, err := c.rpc.GetReportSummary(
		ctx,
		&pb.ReportSummaryRequest{
			From: from,
			To:   to,
		},
	)

	if err != nil {
		return ReportSummary{}, err
	}

	items := make([]ReportItem, 0, len(result.GetTotals()))

	for category, total := range result.GetTotals() {
		items = append(items, ReportItem{
			Category: category,
			Total:    total,
		})
	}

	return ReportSummary{
		From:  from,
		To:    to,
		Items: items,
	}, nil
}

func (c *Client) BulkImport(
	ctx context.Context,
	transactions []Transaction,
	workers int,
) (BulkResult, error) {
	requests := make(
		[]*pb.CreateTransactionRequest,
		0,
		len(transactions),
	)

	for _, tx := range transactions {
		requests = append(
			requests,
			transactionToRequest(tx),
		)
	}

	result, err := c.rpc.BulkImport(
		ctx,
		&pb.BulkImportRequest{
			Transactions: requests,
			Workers:      int32(workers),
		},
	)

	if err != nil {
		return BulkResult{}, err
	}

	response := BulkResult{
		Accepted: result.GetAccepted(),
		Rejected: result.GetRejected(),
		Errors:   make([]BulkError, 0, len(result.GetErrors())),
	}

	for _, item := range result.GetErrors() {
		response.Errors = append(
			response.Errors,
			BulkError{
				Index: int(item.GetIndex()),
				Error: item.GetError(),
			},
		)
	}

	return response, nil
}

func transactionToRequest(
	tx Transaction,
) *pb.CreateTransactionRequest {
	return &pb.CreateTransactionRequest{
		Amount:      tx.Amount,
		Category:    tx.Category,
		Description: tx.Description,
		Date:        tx.Date,
	}
}

func transactionFromProto(tx *pb.Transaction) Transaction {
	return Transaction{
		ID:          int(tx.GetId()),
		Amount:      tx.GetAmount(),
		Category:    tx.GetCategory(),
		Description: tx.GetDescription(),
		Date:        tx.GetDate(),
	}
}

var _ LedgerService = (*Client)(nil)

func (c *Client) GetReportDetails(
	ctx context.Context,
	from, to string,
) (ReportDetails, error) {
	response, err := c.rpc.GetReportDetails(ctx, &pb.ReportSummaryRequest{
		From: from,
		To:   to,
	})

	if err != nil {
		return ReportDetails{}, err
	}

	result := ReportDetails{
		From:       response.GetFrom(),
		To:         response.GetTo(),
		Total:      response.GetTotal(),
		Categories: make([]CategoryReport, 0, len(response.GetCategories())),
	}

	for _, item := range response.GetCategories() {
		result.Categories = append(result.Categories, CategoryReport{
			Category:     item.GetCategory(),
			Spent:        item.GetSpent(),
			Budget:       item.Budget,
			Remaining:    item.Remaining,
			UsagePercent: item.UsagePercent,
		})
	}

	return result, nil
}
