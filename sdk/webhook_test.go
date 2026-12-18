package martianpay

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MartianPay/martianpay-go-sample/pkg/developer"
	"github.com/stretchr/testify/require"
)

func TestWebhookEndpointManagement(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")

		switch request.URL.Path {
		case "/v1/webhook_endpoints/list":
			require.Equal(t, http.MethodPost, request.Method)
			var payload developer.WebhookEndpointListRequest
			require.NoError(t, json.NewDecoder(request.Body).Decode(&payload))
			require.Equal(t, int32(2), payload.Page)
			require.Equal(t, int32(20), payload.PageSize)
			_, _ = writer.Write([]byte(`{"error_code":"success","data":{"webhook_endpoints":[{"id":"wh_123","url":"https://merchant.example/webhooks","status":"inactive"}],"total":1,"page":2,"page_size":20}}`))
		case "/v1/webhook_endpoints":
			require.Equal(t, http.MethodPost, request.Method)
			assertWebhookEndpointPayload(t, request)
			_, _ = writer.Write([]byte(`{"error_code":"success","data":{"id":"wh_123","url":"https://merchant.example/webhooks","status":"active"}}`))
		case "/v1/webhook_endpoints/wh_123":
			switch request.Method {
			case http.MethodGet:
				_, _ = writer.Write([]byte(`{"error_code":"success","data":{"id":"wh_123","url":"https://merchant.example/webhooks","status":"active"}}`))
			case http.MethodPost:
				assertWebhookEndpointPayload(t, request)
				_, _ = writer.Write([]byte(`{"error_code":"success","data":{"id":"wh_123","url":"https://merchant.example/webhooks","status":"active"}}`))
			case http.MethodDelete:
				_, _ = writer.Write([]byte(`{"error_code":"success","data":null}`))
			default:
				t.Fatalf("unexpected method %s", request.Method)
			}
		case "/v1/webhook_endpoints/wh_123/activate":
			require.Equal(t, http.MethodPost, request.Method)
			_, _ = writer.Write([]byte(`{"error_code":"success","data":{"id":"wh_123","status":"active"}}`))
		case "/v1/webhook_endpoints/wh_123/deactivate":
			require.Equal(t, http.MethodPost, request.Method)
			_, _ = writer.Write([]byte(`{"error_code":"success","data":{"id":"wh_123","status":"inactive"}}`))
		case "/v1/webhook_endpoints/wh_123/deliveries":
			require.Equal(t, http.MethodPost, request.Method)
			var payload developer.WebhookDeliveryListRequest
			require.NoError(t, json.NewDecoder(request.Body).Decode(&payload))
			require.Equal(t, int32(3), payload.Page)
			require.Equal(t, int32(25), payload.PageSize)
			_, _ = writer.Write([]byte(`{"error_code":"success","data":{"deliveries":[{"event_id":"evt_123","event_type":"payment_intent.succeeded","response_status":"200 OK","created":1}],"total":1,"page":3,"page_size":25}}`))
		case "/v1/events/evt_123/deliveries":
			require.Equal(t, http.MethodGet, request.Method)
			_, _ = writer.Write([]byte(`{"error_code":"success","data":{"deliveries":[{"event_id":"evt_123","response_status":"200 OK","created":1}]}}`))
		case "/v1/webhook_endpoints/wh_123/events/evt_123/retry", "/v1/events/evt_123/retry":
			require.Equal(t, http.MethodPost, request.Method)
			_, _ = writer.Write([]byte(`{"error_code":"success","data":{"message":"Webhook retry initiated successfully"}}`))
		default:
			t.Fatalf("unexpected path %s", request.URL.Path)
		}
	}))
	t.Cleanup(server.Close)

	client := NewClient("api_key")
	client.BaseURL = server.URL
	url := "https://merchant.example/webhooks"
	params := &developer.WebhookEndpointParams{URL: &url, EnabledEvents: []string{"*"}}

	list, err := client.ListWebhookEndpoints(&developer.WebhookEndpointListRequest{Page: 2, PageSize: 20})
	require.NoError(t, err)
	require.Len(t, list.WebhookEndpoints, 1)
	require.Equal(t, "inactive", list.WebhookEndpoints[0].Status)

	created, err := client.CreateWebhookEndpoint(params)
	require.NoError(t, err)
	require.Equal(t, "active", created.Status)

	got, err := client.GetWebhookEndpoint("wh_123")
	require.NoError(t, err)
	require.Equal(t, "wh_123", got.ID)

	updated, err := client.UpdateWebhookEndpoint("wh_123", params)
	require.NoError(t, err)
	require.Equal(t, "active", updated.Status)

	deactivated, err := client.DeactivateWebhookEndpoint("wh_123")
	require.NoError(t, err)
	require.Equal(t, "inactive", deactivated.Status)

	activated, err := client.ActivateWebhookEndpoint("wh_123")
	require.NoError(t, err)
	require.Equal(t, "active", activated.Status)

	deliveries, err := client.ListWebhookEndpointDeliveries("wh_123", &developer.WebhookDeliveryListRequest{Page: 3, PageSize: 25})
	require.NoError(t, err)
	require.Len(t, deliveries.Deliveries, 1)
	require.Equal(t, "evt_123", deliveries.Deliveries[0].EventID)

	eventDeliveries, err := client.GetWebhookEventDeliveries("evt_123")
	require.NoError(t, err)
	require.Len(t, eventDeliveries.Deliveries, 1)

	retry, err := client.RetryWebhookEndpointDelivery("wh_123", "evt_123")
	require.NoError(t, err)
	require.NotEmpty(t, retry.Message)

	allRetries, err := client.RetryWebhookEvent("evt_123")
	require.NoError(t, err)
	require.NotEmpty(t, allRetries.Message)

	require.NoError(t, client.DeleteWebhookEndpoint("wh_123"))
}

func assertWebhookEndpointPayload(t *testing.T, request *http.Request) {
	t.Helper()
	var payload developer.WebhookEndpointParams
	require.NoError(t, json.NewDecoder(request.Body).Decode(&payload))
	require.NotNil(t, payload.URL)
	require.Equal(t, "https://merchant.example/webhooks", *payload.URL)
	require.Equal(t, []string{"*"}, payload.EnabledEvents)
}
