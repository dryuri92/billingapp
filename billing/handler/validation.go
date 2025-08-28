package handler

import (
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Validator struct {
}

const (
	// For simplicity considering only positive billing items with double digits after comma no more 10000000$ or 300000000GEL
	minBillingItemValueUSD = 0_0
	maxBillingItemValueUSD = 1_000_000

	minBillingItemValueGEL = 0_0
	maxBillingItemValueGEL = 1_000_000
)

var moneyRegex = regexp.MustCompile(`^\d+(\.\d{1,4})?$`)

func (v Validator) CurrencyAmount(val string, currency string) (pgtype.Numeric, error) {
	if !validateAmount(val) {
		return pgtype.Numeric{}, fmt.Errorf("amount %s has invalid format", val)
	}
	compareVal, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return pgtype.Numeric{}, err
	}
	switch currency {
	case "usd":
		if compareVal < minBillingItemValueUSD || compareVal > maxBillingItemValueUSD {
			return pgtype.Numeric{}, fmt.Errorf("unsupported billing item amount for USD %s", val)
		}
	case "gel":
		if compareVal < minBillingItemValueGEL || compareVal > maxBillingItemValueGEL {
			return pgtype.Numeric{}, fmt.Errorf("unsupported billing item amount for GEL %s", val)
		}
	default:
		return pgtype.Numeric{}, fmt.Errorf("supported currency only in USD and GEL not in %s", currency)
	}
	number, err := v.ForwardCurrencyConversionDB(val)
	if err != nil {
		return pgtype.Numeric{}, err
	}
	return number, nil
}

func (v Validator) DateTimeRange(currentDateTime, limitDateTime time.Time) error {
	if limitDateTime.Before(currentDateTime) {
		return fmt.Errorf("datetime %v should be at the past not in the future relevant %v", currentDateTime, limitDateTime)
	}
	return nil
}

func (v Validator) ForwardUUIDConversionDB(uuid string) (*pgtype.UUID, error) {
	dbUUID := new(pgtype.UUID)
	if err := dbUUID.Scan(uuid); err != nil {
		return nil, fmt.Errorf("wrong uuid format %e", err)
	}
	return dbUUID, nil
}

func (v Validator) ReverseUUIDConversionDB(uid pgtype.UUID) (string, error) {
	UUID, err := uid.MarshalJSON()
	if err != nil {
		return "", fmt.Errorf("can not parse uuid from database %e", err)
	}
	if len(string(UUID)) < 2 {
		return string(UUID), nil
	}
	return string(UUID)[1 : len(string(UUID))-1], nil
}

func (v Validator) ForwardCurrencyConversionDB(value string) (pgtype.Numeric, error) {
	number := pgtype.Numeric{}
	if err := number.Scan(value); err != nil {
		return pgtype.Numeric{}, fmt.Errorf("wrong amount %e", err)
	}
	return number, nil
}

func (v Validator) ReverseCurrencyConversionDB(number pgtype.Numeric) (string, error) {
	value, err := number.MarshalJSON()
	if err != nil {
		return "", fmt.Errorf("can not parse uuid from database %e", err)
	}
	return string(value), nil
}

func validateAmount(amount string) bool {
	return moneyRegex.MatchString(amount)
}
