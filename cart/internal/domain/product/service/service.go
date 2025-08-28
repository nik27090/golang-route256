package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"route256/cart/internal/domain/model"
	"route256/cart/internal/infra/http/roud_trippers"
)

type ProductService struct {
	http    *http.Client
	baseURL *url.URL
}

type Opts struct {
	Scheme  string
	Host    string
	Port    int
	Token   string
	Timeout time.Duration
}

func New(opts Opts) (*ProductService, error) {
	if opts.Scheme == "" {
		opts.Scheme = "http"
	}
	if opts.Timeout <= 0 {
		opts.Timeout = time.Second * 5
	}
	if opts.Host == "" || opts.Port <= 0 {
		return nil, fmt.Errorf("host and port are required")
	}

	hostPort := net.JoinHostPort(opts.Host, strconv.Itoa(opts.Port))
	baseURL := &url.URL{
		Scheme: opts.Scheme,
		Host:   hostPort,
	}

	baseTransport := http.DefaultTransport
	authed := &roud_trippers.AuthTransport{
		Token: opts.Token,
		Base:  baseTransport,
	}

	rt := &roud_trippers.RetryTransport{
		Base:       authed,
		MaxRetries: 3,
		RetryStatuses: map[int]struct{}{
			420: {},
			429: {},
		},
		Delay: 150 * time.Millisecond,
	}

	return &ProductService{
		http: &http.Client{
			Transport: rt,
			Timeout:   opts.Timeout,
		},
		baseURL: baseURL,
	}, nil
}

func (c *ProductService) GetOneProductBySku(ctx context.Context, sku uint64) (*model.Product, error) {
	path := fmt.Sprintf("%s/product/%d", c.baseURL, sku)
	u, err := url.Parse(path)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	log.Printf("product-service response status: %s", resp.Status)
	switch resp.StatusCode {
	case http.StatusOK:
		var product model.Product
		if err := json.NewDecoder(resp.Body).Decode(&product); err != nil {
			return nil, err
		}
		return &product, nil
	case http.StatusNotFound:
		return nil, model.ErrProductNotFound
	default:
		return nil, fmt.Errorf("product-service unexpected status %d", resp.StatusCode)
	}
}

func (c *ProductService) GetProducts(ctx context.Context, count int, startAfterSku uint64) ([]*model.Product, error) {
	u := *c.baseURL
	u.Path = strings.TrimRight(c.baseURL.Path, "/") + "/product"

	q := u.Query()
	if count > 0 {
		q.Set("count", strconv.Itoa(count))
	}
	if startAfterSku > 0 {
		q.Set("start_after_sku", strconv.FormatUint(uint64(startAfterSku), 10))
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, model.ErrProductNotFound
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("product-service unexpected status %d", resp.StatusCode)
	}

	var products []struct {
		Name  string `json:"name"`
		Price int32  `json:"price"`
		Sku   int64  `json:"sku"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&products); err != nil {
		return nil, err
	}
	result := make([]*model.Product, 0, len(products))
	for i, p := range products {
		result[i] = &model.Product{
			Name:  p.Name,
			Price: uint32(p.Price),
			Sku:   uint64(p.Sku),
		}
	}
	return result, nil
}
