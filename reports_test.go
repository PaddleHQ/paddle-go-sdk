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

func TestCreateSubscriptionsReportFilterValues(t *testing.T) {
	var body []byte

	client := newReportsTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/reports", r.URL.Path)
		body, _ = io.ReadAll(r.Body)
		_, _ = w.Write([]byte(`{"data":{"id":"rep_01","status":"pending","type":"subscriptions","filters":[]}}`))
	})

	_, err := client.CreateReport(context.Background(), paddle.NewCreateReportRequestSubscriptionsReport(&paddle.SubscriptionsReport{
		Type: paddle.SubscriptionsReportTypeSubscriptions,
		Filters: []paddle.SubscriptionsReportFilters{
			{
				Name:  paddle.SubscriptionsReportFilterNameSubscriptionStatus,
				Value: []paddle.SubscriptionStatusFilter{paddle.SubscriptionStatusFilterActive, paddle.SubscriptionStatusFilterPastDue},
			},
			{
				Name:  paddle.SubscriptionsReportFilterNameSubscriptionScheduledChangeAction,
				Value: []paddle.SubscriptionScheduledChangeActionFilter{paddle.SubscriptionScheduledChangeActionFilterCancel, paddle.SubscriptionScheduledChangeActionFilterNone},
			},
		},
	}))
	require.NoError(t, err)
	assert.JSONEq(t, `{"type":"subscriptions","filters":[{"name":"subscription_status","value":["active","past_due"]},{"name":"subscription_scheduled_change_action","value":["cancel","none"]}]}`, string(body))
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
