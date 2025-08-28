package handler

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCurrencyAmount_ValidUSD(t *testing.T) {
	v := Validator{}

	_, err := v.CurrencyAmount("123.45", "usd")
	require.NoError(t, err)
}

func TestCurrencyAmountValidGEL(t *testing.T) {
	v := Validator{}

	_, err := v.CurrencyAmount("999999.9999", "gel")
	require.NoError(t, err)
}

func TestCurrencyAmountInvalidFormat(t *testing.T) {
	v := Validator{}

	_, err := v.CurrencyAmount("12.34567", "usd") // > 4 decimal places
	assert.Error(t, err)
}

func TestCurrencyAmountOutOfRange(t *testing.T) {
	v := Validator{}

	_, err := v.CurrencyAmount("1000001", "usd") // out of max range
	assert.Error(t, err)
}

func TestCurrencyAmountUnsupportedCurrency(t *testing.T) {
	v := Validator{}

	_, err := v.CurrencyAmount("100.00", "eur")
	assert.Error(t, err)
}

func TestDateTimeRange(t *testing.T) {
	v := Validator{}

	now := time.Now()
	past := now.Add(-time.Hour)
	future := now.Add(time.Hour)

	// Valid: limitDateTime is in the past
	assert.NoError(t, v.DateTimeRange(past, now))

	// Invalid: limitDateTime is before current
	assert.Error(t, v.DateTimeRange(now, past))

	// Valid: same time
	assert.NoError(t, v.DateTimeRange(now, now))

	// Valid: future limit
	assert.NoError(t, v.DateTimeRange(now, future))
}

func TestForwardUUIDConversionDBValid(t *testing.T) {
	v := Validator{}
	u := uuid.New().String()

	_, err := v.ForwardUUIDConversionDB(u)
	require.NoError(t, err)
}

func TestForwardUUIDConversionDBInvalid(t *testing.T) {
	v := Validator{}

	_, err := v.ForwardUUIDConversionDB("not-a-uuid")
	assert.Error(t, err)
}

func TestReverseUUIDConversionDB(t *testing.T) {
	v := Validator{}
	u := uuid.New()

	// Convert forward
	dbUUID, err := v.ForwardUUIDConversionDB(u.String())
	require.NoError(t, err)

	// Convert reverse
	str, err := v.ReverseUUIDConversionDB(*dbUUID)
	require.NoError(t, err)
	assert.Equal(t, u.String(), str)
}

func TestForwardCurrencyConversionDB(t *testing.T) {
	v := Validator{}

	_, err := v.ForwardCurrencyConversionDB("123.45")
	require.NoError(t, err)
}

func TestReverseCurrencyConversionDB(t *testing.T) {
	v := Validator{}

	// Forward first
	num, err := v.ForwardCurrencyConversionDB("123.45")
	require.NoError(t, err)

	str, err := v.ReverseCurrencyConversionDB(num)
	require.NoError(t, err)
	assert.Equal(t, "123.45", str)
}
