package workflow

import (
	"time"

	model "encore.app/billing/models"
	"go.temporal.io/sdk/workflow"
)

func Greeting(ctx workflow.Context, name string) (string, error) {
	options := workflow.ActivityOptions{
		StartToCloseTimeout: time.Second * 5,
	}

	ctx = workflow.WithActivityOptions(ctx, options)

	var result string
	err := workflow.ExecuteActivity(ctx, ComposeGreeting, name).Get(ctx, &result)

	return result, err
}

type BillWorkflowInput struct {
	Name     string
	Currency string
}

func BillWorkflow(ctx workflow.Context, input BillWorkflowInput) error {
	logger := workflow.GetLogger(ctx)
	logger.Info("Workflow is starting now")
	var billingID string
	workflowID := workflow.GetInfo(ctx).WorkflowExecution.ID
	statusOpen := true
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)
	var createResp model.WorkflowBillingCreateResponse
	createReq := model.WorkflowBillingCreateRequest{
		AccountName: input.Name,
		Currency:    input.Currency,
		ActivityID:  workflowID,
	}
	err := workflow.ExecuteActivity(ctx, ActivityBillingCreate, createReq).Get(ctx, &createResp)
	billingID = createResp.BillingID
	if err != nil {
		logger.Error("Can not create billing for id: %s", workflowID)
		return err
	}
	// Channels for signals
	itemCh := workflow.GetSignalChannel(ctx, "addItem")
	closeCh := workflow.GetSignalChannel(ctx, "closeBill")
	selector := workflow.NewSelector(ctx)
	for statusOpen {
		selector.
			AddReceive(itemCh, func(c workflow.ReceiveChannel, more bool) {
				var addItemReq model.WorkflowItemAddRequest
				var addItemResp model.WorkflowItemAddResponse
				c.Receive(ctx, &addItemReq)
				if addItemReq.BillingID != billingID {
					logger.Error("incorrect billing workflow for workflow id: %s billingid: %s, input %s", workflowID, addItemReq.BillingID, billingID)
					return
				}
				for i, item := range addItemReq.Items {
					var curRate string
					err := workflow.ExecuteActivity(ctx, ActivityGetExchangeCurrencyRate, item.Currency, input.Currency).Get(ctx, &curRate)
					if err != nil {
						logger.Error("error while currency conversion: %e", err)
						return
					}
					addItemReq.Items[i].Rate = curRate
				}
				err := workflow.ExecuteActivity(ctx, ActivityBillingItemAdd, addItemReq).Get(ctx, &addItemResp)
				if err != nil {
					logger.Error("error while adding item: %e", err)
					return
				}
			}).
			AddReceive(closeCh, func(c workflow.ReceiveChannel, more bool) {
				var closingBillingID string
				var closeResp model.PostBillingCloseResponse
				c.Receive(ctx, &closingBillingID)
				if closingBillingID != billingID {
					logger.Error("Incorrect billing workflow for workflow id: %s", workflowID)
					return
				}
				err := workflow.ExecuteActivity(ctx, ActivityBillingClose, billingID).Get(ctx, &closeResp)
				if err != nil {
					logger.Error("error while closing billing: %e", err)
					return
				}
				statusOpen = false
				logger.Info("Bill closed")
			}).
			Select(ctx)
	}
	return nil
}
