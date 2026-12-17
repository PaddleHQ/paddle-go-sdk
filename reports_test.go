package paddle_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"
	"github.com/PaddleHQ/paddle-go-sdk/v6/pkg/paddlenotification"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const paymentAttemptsReportJSON = `{
	"id": "rep_01k9m2x4q7z8n3v5b6c1d0e2fg",
	"status": "ready",
	"rows": 12,
	"expires_at": "2026-12-31T00:00:00Z",
	"created_at": "2026-12-01T10:00:00Z",
	"updated_at": "2026-12-01T10:05:00Z",
	"type": "payment_attempts",
	"filters": [
		{"name": "payment_attempt_created_at", "operator": "gte", "value": "2026-11-01T00:00:00Z"},
		{"name": "customer_country_code", "operator": null, "value": ["US", "GB"]},
		{"name": "is_successful", "operator": null, "value": true}
	]
}`

func newReportsTestClient(t *testing.T, handler http.HandlerFunc) *paddle.SDK {
	t.Helper()

	s := httptest.NewServer(handler)
	t.Cleanup(s.Close)

	client, err := paddle.New("test-api-key", paddle.WithBaseURL(s.URL))
	require.NoError(t, err)

	return client
}

func TestCreatePaymentAttemptsReport(t *testing.T) {
	t.Run("sends boolean, date and country filters", func(t *testing.T) {
		var body []byte
		client := newReportsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, http.MethodPost, r.Method)
			assert.Equal(t, "/reports", r.URL.Path)

			var err error
			body, err = io.ReadAll(r.Body)
			assert.NoError(t, err)

			_, _ = w.Write([]byte(`{"data": ` + paymentAttemptsReportJSON + `}`))
		})

		gte := paddle.FilterOperatorGte
		res, err := client.CreateReport(context.Background(), paddle.NewCreateReportRequestPaymentAttemptsReport(&paddle.PaymentAttemptsReport{
			Type: paddle.PaymentAttemptsReportTypePaymentAttempts,
			Filters: []paddle.PaymentAttemptsReportFilters{
				{Name: paddle.PaymentAttemptsReportFilterNamePaymentAttemptCreatedAt, Operator: &gte, Value: "2026-11-01T00:00:00Z"},
				{Name: paddle.PaymentAttemptsReportFilterNameCustomerCountryCode, Value: []string{"US", "GB"}},
				{Name: paddle.PaymentAttemptsReportFilterNameIsSuccessful, Value: true},
				{Name: paddle.PaymentAttemptsReportFilterNameIsNpaIncluded, Value: false},
				{Name: paddle.PaymentAttemptsReportFilterNameIsCustomerPresent, Value: true},
			},
		}))
		require.NoError(t, err)
		assert.Equal(t, paddle.ReportTypePaymentAttempts, res.Type)

		assert.JSONEq(t, `{
			"type": "payment_attempts",
			"filters": [
				{"name": "payment_attempt_created_at", "operator": "gte", "value": "2026-11-01T00:00:00Z"},
				{"name": "customer_country_code", "value": ["US", "GB"]},
				{"name": "is_successful", "value": true},
				{"name": "is_npa_included", "value": false},
				{"name": "is_customer_present", "value": true}
			]
		}`, string(body))
	})
}

func TestGetPaymentAttemptsReport(t *testing.T) {
	client := newReportsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/reports/rep_01k9m2x4q7z8n3v5b6c1d0e2fg", r.URL.Path)
		_, _ = w.Write([]byte(`{"data": ` + paymentAttemptsReportJSON + `}`))
	})

	res, err := client.GetReport(context.Background(), &paddle.GetReportRequest{ReportID: "rep_01k9m2x4q7z8n3v5b6c1d0e2fg"})
	require.NoError(t, err)

	assert.Equal(t, paddle.ReportTypePaymentAttempts, res.Type)
	require.Len(t, res.Filters, 3)
	assert.Equal(t, paddle.ReportFiltersNamePaymentAttemptCreatedAt, res.Filters[0].Name)
	assert.Equal(t, "2026-11-01T00:00:00Z", res.Filters[0].Value)
	assert.Equal(t, []any{"US", "GB"}, res.Filters[1].Value)
	assert.Equal(t, paddle.ReportFiltersNameIsSuccessful, res.Filters[2].Name)
	assert.Equal(t, true, res.Filters[2].Value)
}

func TestListPaymentAttemptsReports(t *testing.T) {
	client := newReportsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/reports", r.URL.Path)
		_, _ = w.Write([]byte(`{"data": [` + paymentAttemptsReportJSON + `], "meta": {"request_id": "req", "pagination": {"per_page": 50, "next": "", "has_more": false, "estimated_total": 1}}}`))
	})

	res, err := client.ListReports(context.Background(), &paddle.ListReportsRequest{})
	require.NoError(t, err)

	var reports []*paddle.Report
	require.NoError(t, res.Iter(context.Background(), func(r *paddle.Report) (bool, error) {
		reports = append(reports, r)
		return true, nil
	}))

	require.Len(t, reports, 1)
	assert.Equal(t, paddle.ReportTypePaymentAttempts, reports[0].Type)
	assert.Equal(t, true, reports[0].Filters[2].Value)
}

func TestReportFilterValueUnmarshal(t *testing.T) {
	tests := map[string]struct {
		json string
		want any
	}{
		"string":       {`{"name": "payment_attempt_created_at", "value": "2026-11-01T00:00:00Z"}`, "2026-11-01T00:00:00Z"},
		"string array": {`{"name": "customer_country_code", "value": ["US", "GB"]}`, []any{"US", "GB"}},
		"true":         {`{"name": "is_successful", "value": true}`, true},
		"false":        {`{"name": "is_npa_included", "value": false}`, false},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var f paddle.ReportFilters
			require.NoError(t, json.Unmarshal([]byte(tt.json), &f))
			assert.Equal(t, tt.want, f.Value)

			var nf paddlenotification.ReportFilters
			require.NoError(t, json.Unmarshal([]byte(tt.json), &nf))
			assert.Equal(t, tt.want, nf.Value)
		})
	}
}

func TestReportCreatedWebhookUnmarshal(t *testing.T) {
	payload := []byte(`{
		"event_id": "evt_01k9m2y0000000000000000000",
		"event_type": "report.created",
		"occurred_at": "2026-12-01T10:00:00.000000Z",
		"notification_id": "ntf_01k9m2y0000000000000000001",
		"data": ` + paymentAttemptsReportJSON + `
	}`)

	var ev paddlenotification.ReportCreated
	require.NoError(t, json.Unmarshal(payload, &ev))

	assert.Equal(t, paddlenotification.ReportTypePaymentAttempts, ev.Data.Type)
	require.Len(t, ev.Data.Filters, 3)
	assert.Equal(t, paddlenotification.ReportFiltersNameIsSuccessful, ev.Data.Filters[2].Name)
	assert.Equal(t, true, ev.Data.Filters[2].Value)
}

const cancellationFlowSessionsReportJSON = `{
	"id": "rep_01kbx9a3c4m2n8p7q6r5s4t3v2",
	"status": "ready",
	"rows": 42,
	"expires_at": "2026-12-31T00:00:00Z",
	"created_at": "2026-12-01T10:00:00Z",
	"updated_at": "2026-12-01T10:05:00Z",
	"type": "cancellation_flow_sessions",
	"filters": [
		{"name": "cancellation_flow_session_created_at", "operator": "gte", "value": "2026-11-01T00:00:00Z"},
		{"name": "cancellation_flow_session_created_at", "operator": "lt", "value": "2026-12-01T00:00:00Z"},
		{"name": "cancellation_flow_id", "operator": null, "value": ["cfl_01jcdd6m9b2nmp4h4ezzv6x1y8"]},
		{"name": "cancellation_flow_session_resolution", "operator": null, "value": ["salvaged", "failed_to_salvage", "abandoned"]}
	]
}`

func TestCreateCancellationFlowSessionsReport(t *testing.T) {
	var body []byte
	client := newReportsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/reports", r.URL.Path)

		var err error
		body, err = io.ReadAll(r.Body)
		assert.NoError(t, err)

		_, _ = w.Write([]byte(`{"data": ` + cancellationFlowSessionsReportJSON + `}`))
	})

	res, err := client.CreateReport(context.Background(), paddle.NewCreateReportRequestCancellationFlowSessionsReport(&paddle.CancellationFlowSessionsReport{
		Type: paddle.CancellationFlowSessionsReportTypeCancellationFlowSessions,
		Filters: []paddle.CancellationFlowSessionsReportFilters{
			{
				Name:     paddle.CancellationFlowSessionsReportFilterNameCancellationFlowSessionCreatedAt,
				Operator: paddle.PtrTo(paddle.FilterOperatorGte),
				Value:    "2026-11-01T00:00:00Z",
			},
			{
				Name:     paddle.CancellationFlowSessionsReportFilterNameCancellationFlowSessionCreatedAt,
				Operator: paddle.PtrTo(paddle.FilterOperatorLt),
				Value:    "2026-12-01T00:00:00Z",
			},
			{
				Name:  paddle.CancellationFlowSessionsReportFilterNameCancellationFlowID,
				Value: []string{"cfl_01jcdd6m9b2nmp4h4ezzv6x1y8"},
			},
			{
				Name: paddle.CancellationFlowSessionsReportFilterNameCancellationFlowSessionResolution,
				Value: []paddle.CancellationFlowSessionResolutionFilter{
					paddle.CancellationFlowSessionResolutionFilterSalvaged,
					paddle.CancellationFlowSessionResolutionFilterFailedToSalvage,
					paddle.CancellationFlowSessionResolutionFilterAbandoned,
				},
			},
		},
	}))
	require.NoError(t, err)

	assert.JSONEq(t, `{
		"type": "cancellation_flow_sessions",
		"filters": [
			{"name": "cancellation_flow_session_created_at", "operator": "gte", "value": "2026-11-01T00:00:00Z"},
			{"name": "cancellation_flow_session_created_at", "operator": "lt", "value": "2026-12-01T00:00:00Z"},
			{"name": "cancellation_flow_id", "value": ["cfl_01jcdd6m9b2nmp4h4ezzv6x1y8"]},
			{"name": "cancellation_flow_session_resolution", "value": ["salvaged", "failed_to_salvage", "abandoned"]}
		]
	}`, string(body))

	assert.Equal(t, paddle.ReportTypeCancellationFlowSessions, res.Type)
	require.Len(t, res.Filters, 4)
	assert.Equal(t, paddle.ReportFiltersNameCancellationFlowID, res.Filters[2].Name)
	assert.Equal(t, paddle.ReportFiltersNameCancellationFlowSessionResolution, res.Filters[3].Name)
	// Filter values decode untyped, as for every report type.
	assert.Equal(t, []any{"salvaged", "failed_to_salvage", "abandoned"}, res.Filters[3].Value)
}

func TestCreateCancellationFlowSessionsReportTypeOnly(t *testing.T) {
	var body []byte
	client := newReportsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ = io.ReadAll(r.Body)
		_, _ = w.Write([]byte(`{"data": ` + cancellationFlowSessionsReportJSON + `}`))
	})

	_, err := client.CreateReport(context.Background(), paddle.NewCreateReportRequestCancellationFlowSessionsReport(&paddle.CancellationFlowSessionsReport{
		Type: paddle.CancellationFlowSessionsReportTypeCancellationFlowSessions,
	}))
	require.NoError(t, err)
	assert.JSONEq(t, `{"type": "cancellation_flow_sessions"}`, string(body))
}

func TestCancellationFlowSessionsReportCreatedWebhook(t *testing.T) {
	payload := []byte(`{
		"event_id": "evt_01kbx9a3c4m2n8p7q6r5s4t3v3",
		"event_type": "report.created",
		"occurred_at": "2026-12-01T10:00:00.000000Z",
		"notification_id": "ntf_01kbx9a3c4m2n8p7q6r5s4t3v4",
		"data": ` + cancellationFlowSessionsReportJSON + `
	}`)

	var ev paddlenotification.ReportCreated
	require.NoError(t, json.Unmarshal(payload, &ev))

	assert.Equal(t, paddlenotification.ReportTypeCancellationFlowSessions, ev.Data.Type)
	require.Len(t, ev.Data.Filters, 4)
	assert.Equal(t, paddlenotification.ReportFiltersNameCancellationFlowSessionCreatedAt, ev.Data.Filters[0].Name)
	assert.Equal(t, paddlenotification.ReportFiltersNameCancellationFlowID, ev.Data.Filters[2].Name)
	assert.Equal(t, paddlenotification.ReportFiltersNameCancellationFlowSessionResolution, ev.Data.Filters[3].Name)
}
