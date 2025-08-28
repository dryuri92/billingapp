package billing

import (
	"context"
	"fmt"

	"encore.app/billing/handler"
	"encore.app/billing/workflow"
	"encore.dev"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

var (
	envName           = encore.Meta().Environment.Name
	billingTaskQueue = envName + "-billing"
)

//encore:service
type Service struct {
	client client.Client
	worker worker.Worker
	h      *handler.HandlerDB
}

func initService() (*Service, error) {
	c, err := client.Dial(client.Options{})
	if err != nil {
		return nil, fmt.Errorf("create temporal client: %v", err)
	}

	w := worker.New(c, billingTaskQueue, worker.Options{})
	w.RegisterWorkflow(workflow.BillWorkflow)
	w.RegisterActivity(workflow.ActivityBillingCreate)
	w.RegisterActivity(workflow.ActivityBillingItemAdd)
	w.RegisterActivity(workflow.ActivityBillingClose)
	w.RegisterActivity(workflow.ActivityGetExchangeCurrencyRate)
	err = w.Start()
	if err != nil {
		c.Close()
		return nil, fmt.Errorf("start temporal worker: %v", err)
	}
	h := handler.NewHandler()
	return &Service{client: c, worker: w, h: h}, nil
}

func (s *Service) Shutdown(force context.Context) {
	s.client.Close()
	s.worker.Stop()
}
