package workflow

import (
	"context"
	"fmt"

	"encore.app/billing/handler"
	. "encore.app/billing/models"
)

var (
	h = handler.NewHandler()
)

func ComposeGreeting(ctx context.Context, name string) (string, error) {
	greeting := fmt.Sprintf("Hello %s!", name)
	return greeting, nil
}

func ActivityBillingCreate(ctx context.Context, createRequest WorkflowBillingCreateRequest) (*WorkflowBillingCreateResponse, error) {
	return h.HandlerBillingCreate(ctx, createRequest)
}

func ActivityBillingItemAdd(ctx context.Context, addItemRequest WorkflowItemAddRequest) (*WorkflowItemAddResponse, error) {
	return h.HandlerAddItem(ctx, addItemRequest)
}

func ActivityBillingClose(ctx context.Context, billingID string) (*PostBillingCloseResponse, error) {
	return h.HandlerCloseBilling(ctx, billingID)
}

func ActivityGetExchangeCurrencyRate(ctx context.Context, currencyFrom, currencyTo string) (string, error) {
	if currencyFrom != "usd" && currencyFrom != "gel" {
		return "", fmt.Errorf("not supported currency from: %s", currencyFrom)
	}
	if currencyTo != "usd" && currencyTo != "gel" {
		return "", fmt.Errorf("not supported currency to: %s", currencyTo)
	}
	return emulateCurrencyExchange(currencyFrom, currencyTo), nil
}

// Function emulating API call to currency exchange service
func emulateCurrencyExchange(currencyFrom, currencyTo string) string {
	if currencyFrom == currencyTo {
		return "1.0000"
	}
	if currencyFrom == "usd" && currencyTo == "gel" {
		return "2.8000"
	}
	return "0.3571"
}
