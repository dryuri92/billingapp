package handler

import (
	"context"

	"encore.app/billing/db"
	"github.com/jackc/pgx/v5/pgtype"
)

type DBQuerier interface {
	InsertBilling(ctx context.Context, arg db.InsertBillingParams) (pgtype.UUID, error)
	InsertBillingItem(ctx context.Context, arg db.InsertBillingItemParams) (pgtype.UUID, error)
	ListAllBils(ctx context.Context, isOpen bool) ([]db.Billing, error)
	ListBillItems(ctx context.Context, billingID pgtype.UUID) ([]db.BillingItem, error)
	ListRangeOpenBils(ctx context.Context, arg db.ListRangeOpenBilsParams) ([]db.Billing, error)
	CloseBilling(ctx context.Context, billingID pgtype.UUID) error
}
