package paddle_test

import (
	"encoding/json"
	"testing"

	paddle "github.com/PaddleHQ/paddle-go-sdk/v6"

	"github.com/stretchr/testify/require"
)

func TestBillingDetailsUpdate_PaymentTerms(t *testing.T) {
	tests := []struct {
		name    string
		details paddle.BillingDetailsUpdate
		want    string
	}{
		{
			name:    "omitted when unset",
			details: paddle.BillingDetailsUpdate{PurchaseOrderNumber: "PO-123"},
			want:    `{"billing_details":{"purchase_order_number":"PO-123"}}`,
		},
		{
			name: "sent when set",
			details: paddle.BillingDetailsUpdate{
				PaymentTerms: paddle.Duration{Interval: paddle.IntervalDay, Frequency: 14},
			},
			want: `{"billing_details":{"payment_terms":{"interval":"day","frequency":14}}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(&paddle.UpdateTransactionRequest{
				TransactionID:  "txn_01h04vsbhqc62t8hmd4z3b578c",
				BillingDetails: paddle.NewPtrPatchField(tt.details),
			})
			require.NoError(t, err)
			require.JSONEq(t, tt.want, string(b))
		})
	}
}
