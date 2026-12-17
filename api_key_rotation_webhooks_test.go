package paddle_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"
	"github.com/PaddleHQ/paddle-go-sdk/v6/pkg/paddlenotification"

	"github.com/stretchr/testify/require"
)

// Spec examples for the api_key_rotation.created and .updated webhooks.
const (
	apiKeyRotationCreatedWebhook = `{"event_id":"evt_01jkdr0rc527wcjdg1txsdxhtk","event_type":"api_key_rotation.created","occurred_at":"2025-08-19T12:58:38.746382Z","notification_id":"ntf_01jkdr1mgbe62eqkh3p0fq8b0s","data":{"id":"apkrot_01jkas9tppn3bhadwpcyag45zd","api_key_id":"apikey_01jkdpbhazdpn3wpcya45as9tg","status":"pending","grace_period_seconds":3600,"new_key_expires_at":null,"expires_at":null,"created_at":"2025-08-19T12:58:38.746382Z","updated_at":"2025-08-19T12:58:38.746382Z"}}`
	apiKeyRotationUpdatedWebhook = `{"event_id":"evt_01jkdrb9yq2v6k4e1m3x8p7c5d","event_type":"api_key_rotation.updated","occurred_at":"2025-08-19T13:10:02.114209Z","notification_id":"ntf_01jkdrba4hm0x2q8v6r9t3w1ye","data":{"id":"apkrot_01jkas9tppn3bhadwpcyag45zd","api_key_id":"apikey_01jkdpbhazdpn3wpcya45as9tg","status":"completed","grace_period_seconds":3600,"new_key_expires_at":null,"expires_at":"2025-08-19T14:10:02.114209Z","created_at":"2025-08-19T12:58:38.746382Z","updated_at":"2025-08-19T13:10:02.114209Z"}}`
	apiKeyRotationUpdatedPayload = `{"id":"apkrot_01jkas9tppn3bhadwpcyag45zd","api_key_id":"apikey_01jkdpbhazdpn3wpcya45as9tg","status":"completed","grace_period_seconds":3600,"new_key_expires_at":null,"expires_at":"2025-08-19T14:10:02.114209Z","created_at":"2025-08-19T12:58:38.746382Z","updated_at":"2025-08-19T13:10:02.114209Z"}`
)

func TestAPIKeyRotationWebhooks(t *testing.T) {
	t.Run("notification payload", func(t *testing.T) {
		var n paddlenotification.APIKeyRotationUpdated
		require.NoError(t, json.Unmarshal([]byte(apiKeyRotationUpdatedWebhook), &n))
		require.Equal(t, "ntf_01jkdrba4hm0x2q8v6r9t3w1ye", n.NotificationID)
		require.Equal(t, paddlenotification.APIKeyRotationStatusCompleted, n.Data.Status)
		require.Equal(t, 3600, n.Data.GracePeriodSeconds)
		require.Nil(t, n.Data.NewKeyExpiresAt)
		require.Equal(t, "2025-08-19T14:10:02.114209Z", *n.Data.ExpiresAt)
	})

	t.Run("events list", func(t *testing.T) {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[` + apiKeyRotationCreatedWebhook + `,` + apiKeyRotationUpdatedWebhook + `],"meta":{"request_id":"r","pagination":{"per_page":50,"next":"","has_more":false,"estimated_total":2}}}`))
		}))
		t.Cleanup(s.Close)

		c, err := paddle.New("pdl_test_key", paddle.WithBaseURL(s.URL))
		require.NoError(t, err)

		res, err := c.ListEvents(t.Context(), &paddle.ListEventsRequest{})
		require.NoError(t, err)

		var got []paddle.Event
		require.NoError(t, res.Iter(t.Context(), func(e paddle.Event) (bool, error) {
			got = append(got, e)
			return true, nil
		}))
		require.Len(t, got, 2)

		created, ok := got[0].(*paddle.APIKeyRotationCreatedEvent)
		require.True(t, ok, "got %T", got[0])
		require.Equal(t, paddlenotification.APIKeyRotationStatusPending, created.Data.Status)

		updated, ok := got[1].(*paddle.APIKeyRotationUpdatedEvent)
		require.True(t, ok, "got %T", got[1])
		require.Equal(t, paddlenotification.APIKeyRotationStatusCompleted, updated.Data.Status)
	})

	t.Run("notification", func(t *testing.T) {
		var n paddle.Notification
		require.NoError(t, json.Unmarshal([]byte(`{"id":"ntf_01jkdrba4hm0x2q8v6r9t3w1ye","type":"api_key_rotation.updated","status":"delivered","payload":`+apiKeyRotationUpdatedWebhook+`}`), &n))

		p, ok := n.Payload.(*paddlenotification.APIKeyRotationUpdated)
		require.True(t, ok, "got %T", n.Payload)
		require.Equal(t, "apkrot_01jkas9tppn3bhadwpcyag45zd", p.Data.ID)
	})

	t.Run("simulation", func(t *testing.T) {
		var sim paddle.Simulation
		require.NoError(t, json.Unmarshal([]byte(`{"id":"ntfsim_01","type":"api_key_rotation.updated","payload":`+apiKeyRotationUpdatedPayload+`}`), &sim))

		p, ok := sim.Payload.(*paddlenotification.APIKeyRotationNotification)
		require.True(t, ok, "got %T", sim.Payload)
		require.Equal(t, "apikey_01jkdpbhazdpn3wpcya45as9tg", p.APIKeyID)
	})

	t.Run("simulation event", func(t *testing.T) {
		var ev paddle.SimulationEvent
		require.NoError(t, json.Unmarshal([]byte(`{"id":"ntfsimevt_01","event_type":"api_key_rotation.created","payload":`+apiKeyRotationUpdatedPayload+`}`), &ev))

		p, ok := ev.Payload.(*paddlenotification.APIKeyRotationNotification)
		require.True(t, ok, "got %T", ev.Payload)
		require.Equal(t, "apkrot_01jkas9tppn3bhadwpcyag45zd", p.ID)
	})
}
