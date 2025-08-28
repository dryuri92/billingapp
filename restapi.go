package billing

import (
	"context"

	model "encore.app/billing/models"
	"encore.app/billing/workflow"
	"encore.dev/beta/errs"
	"go.temporal.io/sdk/client"
)

var (
	eb = errs.B()
)

//encore:api public method=POST path=/v1/billing
func (s *Service) BillingCreate(ctx context.Context, request model.PostBillingCreateRequest) (*model.PostBillingCreateResponse, error) {
	w, err := s.client.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		TaskQueue: billingTaskQueue,
	}, workflow.BillWorkflow, workflow.BillWorkflowInput{
		Name:     request.AccountName,
		Currency: request.Currency,
	})
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to create billing flow").Err()
	}

	return &model.PostBillingCreateResponse{
		ActivityID: w.GetID(),
	}, nil
}

//encore:api public method=POST path=/v1/billing/items
func (s *Service) AddItem(ctx context.Context, request model.PostItemAddRequest) (*model.PostItemAddResponse, error) {
	if err := s.client.SignalWorkflow(ctx, request.ActivityID, "", "addItem", model.WorkflowItemAddRequest{
		BillingID: request.BillingID,
		Items:     request.Items,
	}); err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to add item to billing, billing flow not exist or already closed").Err()
	}
	return &model.PostItemAddResponse{}, nil
}

//encore:api public method=POST path=/v1/billing/close
func (s *Service) CloseBilling(ctx context.Context, request model.PostBillingCloseRequest) (*model.PostBillingCloseResponse, error) {
	if err := s.client.SignalWorkflow(ctx, request.ActivityID, "", "closeBill", request.BillingID); err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to close billing, billing flow not exist or already closed").Err()
	}
	return &model.PostBillingCloseResponse{}, nil
}

//encore:api public method=GET path=/v1/billing/items/:billingID
func (s *Service) ListBillingItems(ctx context.Context, billingID string) (*model.ListBillingItemsResponse, error) {
	return s.h.HandlerListItems(ctx, billingID)
}

//encore:api public method=GET path=/v1/billing/open
func (s *Service) ListOpenBillings(ctx context.Context) (*model.GetListBillingResponse, error) {
	return s.h.HandlerListBillings(ctx, true)
}

//encore:api public method=GET path=/v1/billing/closed
func (s *Service) ListClosedBillings(ctx context.Context) (*model.GetListBillingResponse, error) {
	return s.h.HandlerListBillings(ctx, false)
}

//encore:api public method=POST path=/v1/billing/range
func (s *Service) RangeOpenBillings(ctx context.Context, request model.PostOpenBillingRangeRequest) (*model.PostOpenBillingRangeResponse, error) {
	return s.h.HandlerRangeOpenBillings(ctx, request)
}
