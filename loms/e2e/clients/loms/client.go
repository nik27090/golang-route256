//go:build e2e

package e2e_loms_client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/ozontech/allure-go/pkg/allure"
	"github.com/ozontech/allure-go/pkg/framework/provider"
)

type Client struct {
	baseURL string
	cl      *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		cl:      http.DefaultClient,
	}
}

func (c *Client) OrderCreate(ctx context.Context, t provider.StepCtx, userID int64, items []Item) (orderID int64, statusCode int) {
	payload := OrderCreate{UserID: userID, Items: items}
	body, err := json.Marshal(payload)
	t.Require().NoError(err, "сериализация тела запрос")
	t.WithNewAttachment("request payload", allure.JSON, body)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/order/create", c.baseURL), bytes.NewReader(body))
	t.Require().NoError(err, "создание запроса")

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.cl.Do(req)
	t.Require().NoError(err, "выполнение запроса")
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	t.Require().NoError(err, "не удалось считать ответ")
	t.WithNewAttachment("response body", allure.JSON, respBody)

	if resp.StatusCode != http.StatusOK {
		return 0, resp.StatusCode
	}

	var out OrderCreateResp
	t.Require().NoError(json.Unmarshal(respBody, &out), "десериализация тела ответа")
	orderId, err := strconv.ParseInt(out.OrderID, 10, 64)
	t.Require().NoError(err, "Конвертация json int64 to golang int64")

	return orderId, resp.StatusCode
}

func (c *Client) OrderInfo(ctx context.Context, t provider.StepCtx, orderID int64) (OrderInfo, int) {
	url := fmt.Sprintf("%s/order/info?orderId=%d", c.baseURL, orderID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	t.Require().NoError(err, "создание запроса")

	resp, err := c.cl.Do(req)
	t.Require().NoError(err, "выполнение запроса")
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	t.Require().NoError(err, "не удалось считать ответ")
	t.WithNewAttachment("response body", allure.JSON, body)

	if resp.StatusCode != http.StatusOK {
		return OrderInfo{}, resp.StatusCode
	}

	var orderInfoDto OrderInfoResp
	t.Require().NoError(json.Unmarshal(body, &orderInfoDto), "десериализация тела ответа")

	orderInfo, err := orderInfoDto.ToModel()
	t.Require().NoError(err, "Конвертация OrderInfoResp to OrderInfo")

	return orderInfo, resp.StatusCode
}

func (c *Client) OrderPay(ctx context.Context, t provider.StepCtx, orderID int64) (statusCode int) {
	payload, err := json.Marshal(OrderPayReq{OrderID: orderID})
	t.Require().NoError(err, "сериализация тела запрос")
	t.WithNewAttachment("request body", allure.JSON, payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/order/pay", c.baseURL), bytes.NewReader(payload))
	t.Require().NoError(err, "Создание запроса")

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.cl.Do(req)
	t.Require().NoError(err, "выполнение запроса")
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	t.Require().NoError(err, "не удалось считать ответ")
	t.WithNewAttachment("response body", allure.JSON, body)

	return resp.StatusCode
}

func (c *Client) OrderCancel(ctx context.Context, t provider.StepCtx, orderID int64) (statusCode int) {
	payload, err := json.Marshal(OrderCancelReq{OrderID: orderID})
	t.Require().NoError(err, "сериализация тела запрос")
	t.WithNewAttachment("request body", allure.JSON, payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/order/cancel", c.baseURL), bytes.NewReader(payload))
	t.Require().NoError(err, "создание запроса")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.cl.Do(req)
	t.Require().NoError(err, "выполнение запроса")
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	t.Require().NoError(err, "не удалось считать ответ")
	t.WithNewAttachment("response body", allure.JSON, body)

	return resp.StatusCode
}

func (c *Client) StocksInfo(ctx context.Context, t provider.StepCtx, sku int64) (count uint32, statusCode int) {
	url := fmt.Sprintf("%s/stock/info?sku=%d", c.baseURL, sku) // если сделал query ?sku= — замени тут
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	t.Require().NoError(err, "Создание запроса")

	resp, err := c.cl.Do(req)
	t.Require().NoError(err, "выполнение запроса")
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	t.Require().NoError(err, "не удалось считать ответ")
	t.WithNewAttachment("response body", allure.JSON, body)

	if resp.StatusCode != http.StatusOK {
		return 0, resp.StatusCode
	}

	var out StocksInfoResp
	t.Require().NoError(json.Unmarshal(body, &out), "десериализация тела запроса")

	return out.Count, resp.StatusCode
}
