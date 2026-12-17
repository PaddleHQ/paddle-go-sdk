package paddle_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strconv"
	"time"
)

type stubPath string

const (
	event_types                    stubPath = "testdata/event_types.json"
	events                         stubPath = "testdata/events.json"
	transaction                    stubPath = "testdata/transaction.json"
	transactions                   stubPath = "testdata/transactions.json"
	transactionsPaginatedPg1       stubPath = "testdata/transactions_paginated_pg1.json"
	transactionsPaginatedPg2       stubPath = "testdata/transactions_paginated_pg2.json"
	priceCreatedEvent              stubPath = "testdata/price_created.json"
	simulation                     stubPath = "testdata/simulation.json"
	simulationScenario             stubPath = "testdata/simulation_scenario.json"
	simulations                    stubPath = "testdata/simulations.json"
	simulationRun                  stubPath = "testdata/simulation_run.json"
	simulationRunWithEvents        stubPath = "testdata/simulation_run_with_events.json"
	tooManyRequestsError           stubPath = "testdata/too_many_requests_error.json"
	metricsMonthlyRecurringRevenue stubPath = "testdata/metrics_monthly_recurring_revenue.json"
	checkoutDomain                 stubPath = "testdata/checkout_domain.json"
	subscriptionHistory            stubPath = "testdata/subscription_history.json"
	verification                   stubPath = "testdata/verification.json"
	countries                      stubPath = "testdata/countries.json"
	currencies                     stubPath = "testdata/currencies.json"
	metricsExplore                 stubPath = "testdata/metrics_explore.json"
	metricsExploreEntities         stubPath = "testdata/metrics_explore_entities.json"
	notificationReplay             stubPath = "testdata/notification_replay.json"
	simulationRunEventReplay       stubPath = "testdata/simulation_run_event_replay.json"
	account                        stubPath = "testdata/account.json"
	apiRoot                        stubPath = "testdata/api_root.json"
	balanceCurrency                stubPath = "testdata/balance_currency.json"
	checkoutFeatures               stubPath = "testdata/checkout_features.json"
	checkoutPaymentMethodSettings  stubPath = "testdata/checkout_payment_method_settings.json"
	checkoutRecovery               stubPath = "testdata/checkout_recovery.json"
	checkoutStylesOverlay          stubPath = "testdata/checkout_styles_overlay.json"
	checkoutURL                    stubPath = "testdata/checkout_url.json"
	currencyConversions            stubPath = "testdata/currency_conversions.json"
	statementDescriptorSettings    stubPath = "testdata/statement_descriptor_settings.json"
	taxSettings                    stubPath = "testdata/tax_settings.json"
	apiKey                         stubPath = "testdata/api_key.json"
	apiKeys                        stubPath = "testdata/api_keys.json"
	apiKeyRotation                 stubPath = "testdata/api_key_rotation.json"
	apiKeyRotations                stubPath = "testdata/api_key_rotations.json"
	apiKeyRotationCreated          stubPath = "testdata/api_key_rotation_created.json"
	checkoutStyle                  stubPath = "testdata/checkout_style.json"
	checkoutStyleUpdated           stubPath = "testdata/checkout_style_updated.json"
)

//go:embed testdata
var exampleData embed.FS

type stub struct {
	paths []stubPath
}

type mockServerResponse struct {
	stub       *stub
	body       *[]byte
	statusCode int
	headers    http.Header
}

func mockServerForExample(res mockServerResponse) *httptest.Server {
	call := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		for key, value := range res.headers {
			w.Header().Set(key, value[0])
		}

		statusCode := res.statusCode
		if statusCode == 0 {
			statusCode = http.StatusOK
		}
		w.WriteHeader(statusCode)

		var body []byte

		if res.stub != nil && len(res.stub.paths) > 0 {
			stub := res.stub.paths[0]
			if len(res.stub.paths) > 1 {
				stub = res.stub.paths[call]
			}
			c, err := exampleData.ReadFile(string(stub))
			if err != nil {
				w.Write([]byte(err.Error()))
				return
			}
			body = c
		}

		if res.body != nil {
			body = *res.body
		}

		w.Write(body)
		call++
	}))

	return s
}

// signWebhookForExample signs a payload the way Paddle does, so examples pass verification.
func signWebhookForExample(secretKey, payload string, ts time.Time) string {
	t := strconv.FormatInt(ts.Unix(), 10)

	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(t + ":" + payload))

	return "ts=" + t + ";h1=" + hex.EncodeToString(mac.Sum(nil))
}
