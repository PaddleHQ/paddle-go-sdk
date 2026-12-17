package paddlenotification_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/PaddleHQ/paddle-go-sdk/v6/pkg/paddlenotification"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnmarshal(t *testing.T) {
	t.Run("known event type", func(t *testing.T) {
		n, err := paddlenotification.Unmarshal([]byte(`{"event_id":"evt_01hv9771tccgcm4y810d8zbceh","event_type":"price.created","notification_id":"ntf_01hsdn977e920kbgzt6r6c9rqc","data":{"id":"pri_01gsz8x8sawmvhz1pv30nge1ke"}}`))
		require.NoError(t, err)

		price, ok := n.(*paddlenotification.PriceCreated)
		require.True(t, ok, "got %T", n)
		assert.Equal(t, "pri_01gsz8x8sawmvhz1pv30nge1ke", price.Data.ID)
		assert.Equal(t, "ntf_01hsdn977e920kbgzt6r6c9rqc", price.NotificationID)
	})

	t.Run("unknown event type", func(t *testing.T) {
		n, err := paddlenotification.Unmarshal([]byte(`{"event_id":"evt_02","event_type":"something.new","data":{"id":"x"}}`))
		require.NoError(t, err)

		generic, ok := n.(*paddlenotification.GenericNotificationEvent)
		require.True(t, ok, "got %T", n)
		assert.Equal(t, "evt_02", generic.EventID)
	})

	t.Run("invalid json", func(t *testing.T) {
		_, err := paddlenotification.Unmarshal([]byte(`{`))
		require.Error(t, err)
	})
}

func TestUnmarshal_EveryEventType(t *testing.T) {
	cases := []struct {
		eventType paddlenotification.EventTypeName
		want      paddlenotification.NotificationEvent
	}{
		{paddlenotification.EventTypeNameAddressCreated, &paddlenotification.AddressCreated{}},
		{paddlenotification.EventTypeNameAddressImported, &paddlenotification.AddressImported{}},
		{paddlenotification.EventTypeNameAddressUpdated, &paddlenotification.AddressUpdated{}},
		{paddlenotification.EventTypeNameAdjustmentCreated, &paddlenotification.AdjustmentCreated{}},
		{paddlenotification.EventTypeNameAdjustmentUpdated, &paddlenotification.AdjustmentUpdated{}},
		{paddlenotification.EventTypeNameAPIKeyCreated, &paddlenotification.APIKeyCreated{}},
		{paddlenotification.EventTypeNameAPIKeyExpired, &paddlenotification.APIKeyExpired{}},
		{paddlenotification.EventTypeNameAPIKeyExpiring, &paddlenotification.APIKeyExpiring{}},
		{paddlenotification.EventTypeNameAPIKeyExposureCreated, &paddlenotification.APIKeyExposureCreated{}},
		{paddlenotification.EventTypeNameAPIKeyRevoked, &paddlenotification.APIKeyRevoked{}},
		{paddlenotification.EventTypeNameAPIKeyUpdated, &paddlenotification.APIKeyUpdated{}},
		{paddlenotification.EventTypeNameBusinessCreated, &paddlenotification.BusinessCreated{}},
		{paddlenotification.EventTypeNameBusinessImported, &paddlenotification.BusinessImported{}},
		{paddlenotification.EventTypeNameBusinessUpdated, &paddlenotification.BusinessUpdated{}},
		{paddlenotification.EventTypeNameClientTokenCreated, &paddlenotification.ClientTokenCreated{}},
		{paddlenotification.EventTypeNameClientTokenRevoked, &paddlenotification.ClientTokenRevoked{}},
		{paddlenotification.EventTypeNameClientTokenUpdated, &paddlenotification.ClientTokenUpdated{}},
		{paddlenotification.EventTypeNameCustomerCreated, &paddlenotification.CustomerCreated{}},
		{paddlenotification.EventTypeNameCustomerImported, &paddlenotification.CustomerImported{}},
		{paddlenotification.EventTypeNameCustomerUpdated, &paddlenotification.CustomerUpdated{}},
		{paddlenotification.EventTypeNameDiscountCreated, &paddlenotification.DiscountCreated{}},
		{paddlenotification.EventTypeNameDiscountGroupCreated, &paddlenotification.DiscountGroupCreated{}},
		{paddlenotification.EventTypeNameDiscountGroupUpdated, &paddlenotification.DiscountGroupUpdated{}},
		{paddlenotification.EventTypeNameDiscountImported, &paddlenotification.DiscountImported{}},
		{paddlenotification.EventTypeNameDiscountUpdated, &paddlenotification.DiscountUpdated{}},
		{paddlenotification.EventTypeNamePaymentMethodDeleted, &paddlenotification.PaymentMethodDeleted{}},
		{paddlenotification.EventTypeNamePaymentMethodSaved, &paddlenotification.PaymentMethodSaved{}},
		{paddlenotification.EventTypeNamePayoutCreated, &paddlenotification.PayoutCreated{}},
		{paddlenotification.EventTypeNamePayoutPaid, &paddlenotification.PayoutPaid{}},
		{paddlenotification.EventTypeNamePriceCreated, &paddlenotification.PriceCreated{}},
		{paddlenotification.EventTypeNamePriceImported, &paddlenotification.PriceImported{}},
		{paddlenotification.EventTypeNamePriceUpdated, &paddlenotification.PriceUpdated{}},
		{paddlenotification.EventTypeNameProductCreated, &paddlenotification.ProductCreated{}},
		{paddlenotification.EventTypeNameProductImported, &paddlenotification.ProductImported{}},
		{paddlenotification.EventTypeNameProductUpdated, &paddlenotification.ProductUpdated{}},
		{paddlenotification.EventTypeNameReportCreated, &paddlenotification.ReportCreated{}},
		{paddlenotification.EventTypeNameReportUpdated, &paddlenotification.ReportUpdated{}},
		{paddlenotification.EventTypeNameSubscriptionActivated, &paddlenotification.SubscriptionActivated{}},
		{paddlenotification.EventTypeNameSubscriptionCanceled, &paddlenotification.SubscriptionCanceled{}},
		{paddlenotification.EventTypeNameSubscriptionCreated, &paddlenotification.SubscriptionCreated{}},
		{paddlenotification.EventTypeNameSubscriptionImported, &paddlenotification.SubscriptionImported{}},
		{paddlenotification.EventTypeNameSubscriptionPastDue, &paddlenotification.SubscriptionPastDue{}},
		{paddlenotification.EventTypeNameSubscriptionPaused, &paddlenotification.SubscriptionPaused{}},
		{paddlenotification.EventTypeNameSubscriptionResumed, &paddlenotification.SubscriptionResumed{}},
		{paddlenotification.EventTypeNameSubscriptionTrialing, &paddlenotification.SubscriptionTrialing{}},
		{paddlenotification.EventTypeNameSubscriptionUpdated, &paddlenotification.SubscriptionUpdated{}},
		{paddlenotification.EventTypeNameTransactionBilled, &paddlenotification.TransactionBilled{}},
		{paddlenotification.EventTypeNameTransactionCanceled, &paddlenotification.TransactionCanceled{}},
		{paddlenotification.EventTypeNameTransactionCompleted, &paddlenotification.TransactionCompleted{}},
		{paddlenotification.EventTypeNameTransactionCreated, &paddlenotification.TransactionCreated{}},
		{paddlenotification.EventTypeNameTransactionPaid, &paddlenotification.TransactionPaid{}},
		{paddlenotification.EventTypeNameTransactionPastDue, &paddlenotification.TransactionPastDue{}},
		{paddlenotification.EventTypeNameTransactionPaymentFailed, &paddlenotification.TransactionPaymentFailed{}},
		{paddlenotification.EventTypeNameTransactionReady, &paddlenotification.TransactionReady{}},
		{paddlenotification.EventTypeNameTransactionRevised, &paddlenotification.TransactionRevised{}},
		{paddlenotification.EventTypeNameTransactionUpdated, &paddlenotification.TransactionUpdated{}},
	}

	for _, c := range cases {
		t.Run(string(c.eventType), func(t *testing.T) {
			n, err := paddlenotification.Unmarshal([]byte(fmt.Sprintf(`{"event_id":"evt_01hv9771tccgcm4y810d8zbceh","event_type":%q,"data":{}}`, c.eventType)))
			require.NoError(t, err)
			assert.Equal(t, reflect.TypeOf(c.want), reflect.TypeOf(n))

			// paddle.HandleWebhook only accepts types that implement Event.
			e, ok := n.(paddlenotification.Event)
			require.True(t, ok)
			assert.Equal(t, "evt_01hv9771tccgcm4y810d8zbceh", e.ID())
			assert.Equal(t, c.eventType, e.Type())
		})
	}
}
