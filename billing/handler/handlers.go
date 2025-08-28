package handler

import (
	"context"
	"fmt"
	"time"

	"encore.app/billing/db"
	model "encore.app/billing/models"
	"encore.dev/beta/errs"
	"encore.dev/storage/sqldb"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Handlers interface {
	HandlerBillingCreate(ctx context.Context, request model.WorkflowBillingCreateRequest) (*model.WorkflowBillingCreateResponse, error)
	HandlerAddItem(ctx context.Context, request model.PostItemAddRequest) (*model.WorkflowItemAddResponse, error)
	HandlerListBillings(ctx context.Context, isOpen bool) (*model.GetListBillingResponse, error)
	HandlerRangeOpenBillings(ctx context.Context, request model.PostBillingCreateRequest) (*model.PostOpenBillingRangeResponse, error)
	HandlerListItems(ctx context.Context, billingID string) (*model.ListBillingItemsResponse, error)
	HandlerCloseBilling(ctx context.Context, billingID string) (*model.PostBillingCloseResponse, error)
}

type QueriesAdapter struct {
	Queries DBQuerier
	WithTx  func(tx pgx.Tx) DBQuerier
}

type HandlerDB struct {
	pgxdb     *pgxpool.Pool
	query     QueriesAdapter
	validator Validator
}

var (
	eb = errs.B()
)

func NewHandler() *HandlerDB {
	db.Prepare()
	pgxdb := sqldb.Driver(db.BillingDB)
	query := db.New(pgxdb)
	return &HandlerDB{
		pgxdb: pgxdb,
		query: QueriesAdapter{Queries: query,
			WithTx: func(tx pgx.Tx) DBQuerier {
				qTx := query.WithTx(tx)
				return qTx
			}},
	}
}

func (h *HandlerDB) HandlerBillingCreate(ctx context.Context, request model.WorkflowBillingCreateRequest) (*model.WorkflowBillingCreateResponse, error) {
	tx, err := h.pgxdb.Begin(ctx)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to start transaction").Err()
	}
	defer tx.Rollback(context.Background()) // committed explicitly on success

	queriesWithTx := h.query.WithTx(tx)

	billingID, err := queriesWithTx.InsertBilling(ctx, db.InsertBillingParams{
		AccountName: request.AccountName,
		Currency:    request.Currency,
		ActivityID:  request.ActivityID,
	})
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to create a billing").Err()
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to commit transaction").Err()
	}
	uuidBilling, err := h.validator.ReverseUUIDConversionDB(billingID)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Internal).Msg("can not return uuid").Err()
	}
	return &model.WorkflowBillingCreateResponse{
		BillingID: uuidBilling,
	}, nil
}

func (h *HandlerDB) HandlerAddItem(ctx context.Context, request model.WorkflowItemAddRequest) (*model.WorkflowItemAddResponse, error) {
	tx, err := h.pgxdb.Begin(ctx)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to start db transaction").Err()
	}
	defer tx.Rollback(context.Background()) // committed explicitly on success
	uuid, err := h.validator.ForwardUUIDConversionDB(request.BillingID)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.InvalidArgument).Msg("wrong uuid format").Err()
	}
	queriesWithTx := h.query.WithTx(tx)
	var ids []string
	for _, item := range request.Items {
		numericVal, err := h.validator.CurrencyAmount(item.Value, item.Currency)
		if err != nil {
			return nil, eb.Cause(err).Code(errs.InvalidArgument).Msg("wrong amount").Err()
		}
		rateVal, err := h.validator.CurrencyAmount(item.Rate, item.Currency)
		if err != nil {
			return nil, eb.Cause(err).Code(errs.InvalidArgument).Msg("wrong currency rate").Err()
		}
		uid, err := queriesWithTx.InsertBillingItem(ctx, db.InsertBillingItemParams{
			BillingID:    *uuid,
			ItemName:     item.ItemName,
			Currency:     item.Currency,
			Value:        numericVal,
			CurrencyRate: rateVal,
		})
		if err != nil {
			return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to add item to a billing").Err()
		} else {
			itemUUID, err := h.validator.ReverseUUIDConversionDB(uid)
			if err != nil {
				return nil, eb.Cause(err).Code(errs.Internal).Msg("can not return uuid").Err()
			}
			ids = append(ids, itemUUID)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to commit transaction").Err()
	}

	return &model.WorkflowItemAddResponse{
		IDs: ids,
	}, nil
}

func (h *HandlerDB) HandlerListBillings(ctx context.Context, isOpen bool) (*model.GetListBillingResponse, error) {
	billings, err := h.query.Queries.ListAllBils(ctx, isOpen)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to query billing items").Err()
	}
	bills, err := h.billingToApi(ctx, billings)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Internal).Msg("failed to get items for billing").Err()
	}
	return &model.GetListBillingResponse{
		Billings: bills,
	}, nil
}

func (h *HandlerDB) HandlerListItems(ctx context.Context, billingID string) (*model.ListBillingItemsResponse, error) {
	byteUUID, err := h.validator.ForwardUUIDConversionDB(billingID)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.InvalidArgument).Msg("wrong uuid format").Err()
	}
	items, err := h.getBillingItems(ctx, *byteUUID)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Internal).Msg("failed to get items for billing").Err()
	}
	return &model.ListBillingItemsResponse{
		BillingID: billingID,
		Items:     items,
	}, nil
}

func (h *HandlerDB) HandlerRangeOpenBillings(ctx context.Context, request model.PostOpenBillingRangeRequest) (*model.PostOpenBillingRangeResponse, error) {
	if err := h.validator.DateTimeRange(request.SinceTime, time.Now()); err != nil {
		return nil, eb.Cause(err).Code(errs.InvalidArgument).Msg("since time should be at the past").Err()
	}
	if err := h.validator.DateTimeRange(request.UpToTime, time.Now()); err != nil {
		return nil, eb.Cause(err).Code(errs.InvalidArgument).Msg("up time should be at the past").Err()
	}
	if err := h.validator.DateTimeRange(request.SinceTime, request.UpToTime); err != nil {
		return nil, eb.Cause(err).Code(errs.InvalidArgument).Msg("since past should be before upTo time").Err()
	}
	tx, err := h.pgxdb.Begin(ctx)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to start db transaction").Err()
	}
	defer tx.Rollback(context.Background()) // committed explicitly on success

	queriesWithTx := h.query.WithTx(tx)

	billings, err := queriesWithTx.ListRangeOpenBils(ctx, db.ListRangeOpenBilsParams{
		CreatedAt:   pgtype.Timestamptz{Time: request.SinceTime, Valid: true},
		CreatedAt_2: pgtype.Timestamptz{Time: request.UpToTime, Valid: true},
	})
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to get a billing").Err()
	}
	bills, err := h.billingToApi(ctx, billings)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Internal).Msg("failed to get items for billing").Err()
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to commit transaction").Err()
	}

	return &model.PostOpenBillingRangeResponse{
		Billings: bills,
	}, nil
}

func (h *HandlerDB) HandlerCloseBilling(ctx context.Context, billingID string) (*model.PostBillingCloseResponse, error) {
	byteUUID, err := h.validator.ForwardUUIDConversionDB(billingID)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.InvalidArgument).Msg("wrong uuid format").Err()
	}
	tx, err := h.pgxdb.Begin(ctx)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to start db transaction").Err()
	}
	defer tx.Rollback(context.Background()) // committed explicitly on success

	queriesWithTx := h.query.WithTx(tx)
	err = queriesWithTx.CloseBilling(ctx, *byteUUID)
	if err != nil {
		return nil, eb.Cause(err).Code(errs.Internal).Msg("can not close a bill").Err()
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, eb.Cause(err).Code(errs.Unavailable).Msg("failed to commit transaction").Err()
	}
	return &model.PostBillingCloseResponse{}, nil
}

func (h *HandlerDB) billingToApi(ctx context.Context, billings []db.Billing) ([]model.Billing, error) {
	var result []model.Billing
	for _, b := range billings {
		amount, err := h.validator.ReverseCurrencyConversionDB(b.TotalAmount)
		if err != nil {
			return nil, err
		}
		billingUUID, err := h.validator.ReverseUUIDConversionDB(b.BillingID)
		if err != nil {
			return nil, err
		}
		result = append(result, model.Billing{
			BillingID:            string(billingUUID),
			ActivityID:           b.ActivityID,
			AccountName:          b.AccountName,
			IsOpen:               b.IsOpen,
			IsTotalAmountCharged: b.IsTotalAmountCharged,
			CloseDatetime:        &b.CloseDatetime.Time,
			TotalAmount:          amount,
			Currency:             b.Currency,
			CreatedAt:            b.CreatedAt.Time,
			UpdatedAt:            b.UpdatedAt.Time,
		})
		items, err := h.getBillingItems(ctx, b.BillingID)
		if err != nil {
			return nil, fmt.Errorf("can not list items for billing")
		}
		result[len(result)-1].Items = items
	}
	return result, nil
}

func (h *HandlerDB) getBillingItems(ctx context.Context, billingID pgtype.UUID) ([]model.BillingItem, error) {
	items, err := h.query.Queries.ListBillItems(ctx, billingID)
	if err != nil {
		return nil, err
	}
	var result []model.BillingItem
	for _, item := range items {
		value, err := h.validator.ReverseCurrencyConversionDB(item.Value)
		if err != nil {
			return nil, err
		}
		itemUUID, err := h.validator.ReverseUUIDConversionDB(item.ItemID)
		if err != nil {
			return nil, err
		}
		result = append(result, model.BillingItem{
			ItemID:      string(itemUUID),
			ItemName:    item.ItemName,
			Currency:    item.Currency,
			AddDatetime: item.AddDatetime.Time,
			Value:       value,
		})
	}
	return result, nil
}
