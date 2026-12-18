package martianpay

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MartianPay/martianpay-go-sample/pkg/developer"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

func TestUpsertProductVariantPlanPrice(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		require.Equal(t, http.MethodPost, request.Method)
		require.Equal(t, "/v1/products/product_1/variants/variant_1/selling_plans/plan_1/price", request.URL.Path)
		var payload developer.ProductVariantPlanPriceUpsertRequest
		require.NoError(t, json.NewDecoder(request.Body).Decode(&payload))
		require.True(t, decimal.RequireFromString("109").Equal(payload.Price.Amount))
		writer.Header().Set("Content-Type", "application/json")
		_, _ = writer.Write([]byte(`{"code":0,"error_code":"","msg":"ok","data":{"product_id":"product_1","variant_id":"variant_1","selling_plan_id":"plan_1","price":{"asset_id":"USD","amount":"109"},"version":2}}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient("api_key")
	client.BaseURL = server.URL
	price, err := client.UpsertProductVariantPlanPrice("product_1", "variant_1", "plan_1", &developer.ProductVariantPlanPriceUpsertRequest{
		Price: developer.NewAssetAmount(decimal.RequireFromString("109"), "USD", 2),
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), price.Version)
	require.True(t, decimal.RequireFromString("109").Equal(price.Price.Amount))
}
