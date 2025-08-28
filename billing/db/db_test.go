package db

import (
	"context"
	"testing"
	"time"

	"encore.dev/et" // Encore's testing package
	"encore.dev/storage/sqldb"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/stretchr/testify/require"
)

var (
	conn *sqldb.Database
	q    *Queries
)

func TestDB(t *testing.T) {
	conn, _ = et.NewTestDatabase(context.Background(), "billing")
	pgxdb := sqldb.Driver(conn)
	q = New(pgxdb)
}

func TestBillingFlow(t *testing.T) {
	TestDB(t)
	ctx := context.Background()

	// 1. InsertBilling
	billingID, err := q.InsertBilling(ctx, InsertBillingParams{
		AccountName: "acc1",
		Currency:    "USD",
	})
	require.NoError(t, err)
	require.True(t, billingID.Valid)

	// 2. InsertBillingItem
	val := pgtype.Numeric{}
	_ = val.Scan("100")
	rate := pgtype.Numeric{}
	_ = rate.Scan("100")
	itemID, err := q.InsertBillingItem(ctx, InsertBillingItemParams{
		BillingID:    billingID,
		ItemName:     "item1",
		Currency:     "USD",
		Value:        val,
		CurrencyRate: rate,
	})
	require.NoError(t, err)
	require.True(t, itemID.Valid)

	// 3. ListBillItems
	items, err := q.ListBillItems(ctx, billingID)
	require.NoError(t, err)
	require.NotEmpty(t, items)
	require.Equal(t, "item1", items[0].ItemName)

	// 5. ChargeBilling
	err = q.ChargeBilling(ctx, billingID)
	require.NoError(t, err)

	// 6. CloseBilling
	err = q.CloseBilling(ctx, billingID)
	require.NoError(t, err)

	// 7. ListAllBils (closed)
	closedBills, err := q.ListAllBils(ctx, false)
	require.NoError(t, err)
	require.NotEmpty(t, closedBills)

	// 8. ListRangeOpenBils (should be empty because closed)
	now := pgtype.Timestamptz{Time: time.Now(), Valid: true}
	openBills, err := q.ListRangeOpenBils(ctx, ListRangeOpenBilsParams{
		CreatedAt:   now,
		CreatedAt_2: now,
	})
	require.NoError(t, err)
	require.Empty(t, openBills)
}
