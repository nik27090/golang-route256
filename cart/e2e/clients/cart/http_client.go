//go:build e2e

package e2e_client_cart

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/ozontech/allure-go/pkg/allure"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"golang.org/x/net/context"
	"io"
	"net/http"
	"route256/cart/internal/dto"
)

type Client struct {
	baseUrl string
	cl      *http.Client
}

func NewClient(baseUrl string) *Client {
	return &Client{
		baseUrl: baseUrl,
		cl:      http.DefaultClient,
	}
}

func (c *Client) AddItem(ctx context.Context, t provider.StepCtx, userID, sku int64, count int64) int {
	data, err := json.Marshal(addItemRequest{
		Count: count,
	})
	t.Require().NoError(err, "сериализация тела запроса")
	t.WithNewAttachment("request payload", allure.JSON, data)

	url := fmt.Sprintf("%s/user/%d/cart/%d", c.baseUrl, userID, sku)
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(data))
	t.Require().NoError(err, "создание запроса")

	r.Header.Add("Content-Type", "application/json")

	res, err := c.cl.Do(r)
	t.Require().NoError(err, "выполнение запроса")
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	t.Require().NoError(err, "не удалось считать ответ")
	t.WithNewAttachment("response body", allure.JSON, body)

	return res.StatusCode
}

func (c *Client) GetCart(ctx context.Context, t provider.StepCtx, userID int64) (*dto.CartResponse, int) {
	url := fmt.Sprintf("%s/user/%d/cart", c.baseUrl, userID)
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	t.Require().NoError(err, "создание запроса")

	res, err := c.cl.Do(r)
	t.Require().NoError(err, "выполнение запроса")
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	t.Require().NoError(err, "считывание ответа")
	t.WithNewAttachment("response body", allure.JSON, body)

	if res.StatusCode != http.StatusOK {
		return &dto.CartResponse{}, res.StatusCode
	}

	resp := &dto.CartResponse{}

	err = json.Unmarshal(body, resp)
	t.Require().NoError(err, "парсинг ответа")

	return resp, res.StatusCode
}

func (c *Client) DeleteItem(ctx context.Context, t provider.StepCtx, userID, sku int64) int {
	url := fmt.Sprintf("%s/user/%d/cart/%d", c.baseUrl, userID, sku)
	r, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	t.Require().NoError(err, "создание запроса")

	res, err := c.cl.Do(r)
	t.Require().NoError(err, "выполнение запроса")
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	t.Require().NoError(err, "считывание ответа")
	t.WithNewAttachment("response body", allure.JSON, body)

	return res.StatusCode
}
