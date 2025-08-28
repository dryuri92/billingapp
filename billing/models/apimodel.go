package models

import "time"

type (
	//Base models
	BillingItem struct {
		ItemID      string    `json:"item_id"`
		ItemName    string    `json:"item_name"`
		Currency    string    `json:"currency"`
		AddDatetime time.Time `json:"add_datetime"`
		Value       string    `json:"value"`
	}

	Billing struct {
		BillingID            string     `json:"billing_id"`
		ActivityID           string     `json:"activity_id"`
		AccountName          string     `json:"account_name"`
		IsOpen               bool       `json:"is_open"`
		IsTotalAmountCharged bool       `json:"is_total_amount_charged"`
		CloseDatetime        *time.Time `json:"close_datetime,omitempty"`
		TotalAmount          string     `json:"total_amount"`
		Currency             string     `json:"currency"`
		CreatedAt            time.Time  `json:"created_at"`
		UpdatedAt            time.Time  `json:"updated_at"`

		Items []BillingItem `json:"items,omitempty"`
	}
	// Post Billing Create structs
	PostBillingCreateRequest struct {
		AccountName string `json:"account_name"`
		Currency    string `json:"currency"`
	}

	WorkflowBillingCreateRequest struct {
		AccountName string `json:"account_name"`
		Currency    string `json:"currency"`
		ActivityID  string `json:"activity_id"`
	}

	PostBillingCreateResponse struct {
		ActivityID string `json:"activity_id"`
	}

	WorkflowBillingCreateResponse struct {
		BillingID string `json:"billing_id"`
	}

	// Post Add Items structs
	PostItemAddRequest struct {
		BillingID  string           `json:"billing_id"`
		ActivityID string           `json:"activity_id"`
		Items      []BillingItemAdd `json:"items"`
	}

	WorkflowItemAddRequest struct {
		BillingID string           `json:"billing_id"`
		Items     []BillingItemAdd `json:"items"`
	}

	BillingItemAdd struct {
		ItemName string `json:"item_name"`
		Currency string `json:"currency"`
		Value    string `json:"value"`
		Rate     string `json:"currency_rate"`
	}

	PostItemAddResponse struct{}

	WorkflowItemAddResponse struct {
		IDs []string `json:"ids"`
	}

	// Get List Items structs
	ListBillingItemsResponse struct {
		BillingID string        `json:"billing_id"`
		Items     []BillingItem `json:"items"`
	}

	// Get List Billings structs
	GetListBillingResponse struct {
		Billings []Billing `json:"billing"`
	}
	// Post Billing Range structs
	PostOpenBillingRangeResponse struct {
		Billings []Billing `json:"billing"`
	}

	PostOpenBillingRangeRequest struct {
		SinceTime time.Time `json:"since"`
		UpToTime  time.Time `json:"upto"`
	}
	//Post Billing Close structs
	PostBillingCloseRequest struct {
		ActivityID string `json:"activity_id"`
		BillingID  string `json:"billing_id"`
	}

	PostBillingCloseResponse struct{}
)
