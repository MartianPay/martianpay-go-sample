package martianpay

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MartianPay/martianpay-go-sample/pkg/developer"
	"github.com/stretchr/testify/require"
)

func TestPaymentLinkPaymentMethodConfiguration(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		switch request.URL.Path {
		case "/v1/payment_links":
			require.Equal(t, http.MethodPost, request.Method)
			var payload developer.PaymentLinkCreateRequest
			require.NoError(t, json.NewDecoder(request.Body).Decode(&payload))
			require.NotNil(t, payload.QuantityEditable)
			require.False(t, *payload.QuantityEditable)
			require.Equal(t, []developer.PaymentMethodType{
				developer.PaymentMethodTypeCards,
				developer.PaymentMethodTypeWechatPay,
				developer.PaymentMethodTypeAlipay,
			}, payload.AllowedPaymentMethods)
			_, _ = writer.Write([]byte(`{"error_code":"success","data":{"id":"plink_123","quantity_editable":false,"allowed_payment_methods":["cards","wechat_pay","alipay"]}}`))
		case "/v1/payment_links/plink_123":
			require.Equal(t, http.MethodPost, request.Method)
			var payload developer.PaymentLinkUpdateRequest
			require.NoError(t, json.NewDecoder(request.Body).Decode(&payload))
			require.NotNil(t, payload.AllowedPaymentMethods)
			require.Equal(t, []developer.PaymentMethodType{developer.PaymentMethodTypeGifpay}, *payload.AllowedPaymentMethods)
			_, _ = writer.Write([]byte(`{"error_code":"success","data":{"id":"plink_123","allowed_payment_methods":["gifpay"]}}`))
		default:
			t.Fatalf("unexpected path %s", request.URL.Path)
		}
	}))
	t.Cleanup(server.Close)

	client := NewClient("api_key")
	client.BaseURL = server.URL
	quantityEditable := false
	created, err := client.CreatePaymentLink(&developer.PaymentLinkCreateRequest{
		QuantityEditable: &quantityEditable,
		AllowedPaymentMethods: []developer.PaymentMethodType{
			developer.PaymentMethodTypeCards,
			developer.PaymentMethodTypeWechatPay,
			developer.PaymentMethodTypeAlipay,
		},
	})
	require.NoError(t, err)
	require.False(t, created.QuantityEditable)

	allowedPaymentMethods := []developer.PaymentMethodType{developer.PaymentMethodTypeGifpay}
	updated, err := client.UpdatePaymentLink("plink_123", &developer.PaymentLinkUpdateRequest{
		AllowedPaymentMethods: &allowedPaymentMethods,
	})
	require.NoError(t, err)
	require.Equal(t, allowedPaymentMethods, updated.AllowedPaymentMethods)
}
