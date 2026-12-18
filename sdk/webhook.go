package martianpay

import (
	"fmt"

	"github.com/MartianPay/martianpay-go-sample/pkg/developer"
)

// ListWebhookEndpoints retrieves active and inactive webhook endpoints.
func (c *Client) ListWebhookEndpoints(params *developer.WebhookEndpointListRequest) (*developer.WebhookEndpointListResponse, error) {
	var resp developer.WebhookEndpointListResponse
	if err := c.sendRequest("POST", "/v1/webhook_endpoints/list", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// CreateWebhookEndpoint creates an active webhook endpoint.
func (c *Client) CreateWebhookEndpoint(params *developer.WebhookEndpointParams) (*developer.WebhookEndpoint, error) {
	var resp developer.WebhookEndpoint
	if err := c.sendRequest("POST", "/v1/webhook_endpoints", params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetWebhookEndpoint retrieves a webhook endpoint by ID.
func (c *Client) GetWebhookEndpoint(endpointID string) (*developer.WebhookEndpoint, error) {
	var resp developer.WebhookEndpoint
	if err := c.sendRequest("GET", fmt.Sprintf("/v1/webhook_endpoints/%s", endpointID), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// UpdateWebhookEndpoint updates a webhook endpoint URL, description, or subscriptions.
func (c *Client) UpdateWebhookEndpoint(endpointID string, params *developer.WebhookEndpointParams) (*developer.WebhookEndpoint, error) {
	var resp developer.WebhookEndpoint
	if err := c.sendRequest("POST", fmt.Sprintf("/v1/webhook_endpoints/%s", endpointID), params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// DeleteWebhookEndpoint permanently deletes a webhook endpoint.
func (c *Client) DeleteWebhookEndpoint(endpointID string) error {
	return c.sendRequest("DELETE", fmt.Sprintf("/v1/webhook_endpoints/%s", endpointID), nil, nil)
}

// ActivateWebhookEndpoint resumes delivery to an inactive endpoint.
func (c *Client) ActivateWebhookEndpoint(endpointID string) (*developer.WebhookEndpoint, error) {
	return c.updateWebhookEndpointStatus(endpointID, "activate")
}

// DeactivateWebhookEndpoint stops delivery until the endpoint is activated again.
func (c *Client) DeactivateWebhookEndpoint(endpointID string) (*developer.WebhookEndpoint, error) {
	return c.updateWebhookEndpointStatus(endpointID, "deactivate")
}

// ListWebhookEndpointDeliveries lists delivery attempts for an endpoint.
func (c *Client) ListWebhookEndpointDeliveries(endpointID string, params *developer.WebhookDeliveryListRequest) (*developer.WebhookDeliveryListResponse, error) {
	var resp developer.WebhookDeliveryListResponse
	path := fmt.Sprintf("/v1/webhook_endpoints/%s/deliveries", endpointID)
	if err := c.sendRequest("POST", path, params, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetWebhookEventDeliveries retrieves delivery attempts across endpoints for an event.
func (c *Client) GetWebhookEventDeliveries(eventID string) (*developer.WebhookEventDeliveriesResponse, error) {
	var resp developer.WebhookEventDeliveriesResponse
	path := fmt.Sprintf("/v1/events/%s/deliveries", eventID)
	if err := c.sendRequest("GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RetryWebhookEndpointDelivery queues a retry for an event at one endpoint.
func (c *Client) RetryWebhookEndpointDelivery(endpointID, eventID string) (*developer.WebhookRetryResponse, error) {
	var resp developer.WebhookRetryResponse
	path := fmt.Sprintf("/v1/webhook_endpoints/%s/events/%s/retry", endpointID, eventID)
	if err := c.sendRequest("POST", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// RetryWebhookEvent queues delivery retries to all active endpoints for an event.
func (c *Client) RetryWebhookEvent(eventID string) (*developer.WebhookRetryResponse, error) {
	var resp developer.WebhookRetryResponse
	path := fmt.Sprintf("/v1/events/%s/retry", eventID)
	if err := c.sendRequest("POST", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) updateWebhookEndpointStatus(endpointID, action string) (*developer.WebhookEndpoint, error) {
	var resp developer.WebhookEndpoint
	path := fmt.Sprintf("/v1/webhook_endpoints/%s/%s", endpointID, action)
	if err := c.sendRequest("POST", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
