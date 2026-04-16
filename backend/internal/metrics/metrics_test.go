package metrics

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRecordHTTPRequest(t *testing.T) {
	method := "GET"
	endpoint := "/test"
	statusCode := 200
	duration := 100 * time.Millisecond

	RecordHTTPRequest(method, endpoint, statusCode, duration)

	counter, err := HTTPRequestsTotal.GetMetricWithLabelValues(method, endpoint, "200")
	assert.NoError(t, err)
	assert.NotNil(t, counter)

	histogram, err := HTTPRequestDuration.GetMetricWithLabelValues(method, endpoint)
	assert.NoError(t, err)
	assert.NotNil(t, histogram)
}

func TestIncrementInFlight(t *testing.T) {
	method := "POST"
	endpoint := "/api/test"

	IncrementInFlight(method, endpoint)

	gauge, err := HTTPRequestsInFlight.GetMetricWithLabelValues(method, endpoint)
	assert.NoError(t, err)
	assert.NotNil(t, gauge)
}

func TestDecrementInFlight(t *testing.T) {
	method := "PUT"
	endpoint := "/api/update"

	IncrementInFlight(method, endpoint)
	DecrementInFlight(method, endpoint)

	gauge, err := HTTPRequestsInFlight.GetMetricWithLabelValues(method, endpoint)
	assert.NoError(t, err)
	assert.NotNil(t, gauge)
}

