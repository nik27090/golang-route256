package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"route256/cart/internal/infra/logger"
	"route256/cart/internal/infra/sync/errgroup"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"route256/cart/internal/domain/model"
	"route256/cart/internal/infra/http/round_trippers"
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
	Limit   int
	Burst   int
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
		return nil, errors.New("host and port are required")
	}

	hostPort := net.JoinHostPort(opts.Host, strconv.Itoa(opts.Port))
	baseURL := &url.URL{
		Scheme: opts.Scheme,
		Host:   hostPort,
	}

	baseTransport := http.DefaultTransport

	traced := otelhttp.NewTransport(baseTransport)

	mrt := &round_trippers.MetricsRoundTripper{
		Base: traced,
	}

	authed := &round_trippers.AuthTransport{
		Token: opts.Token,
		Base:  mrt,
	}

	rt := &round_trippers.RetryTransport{
		Base:       authed,
		MaxRetries: 3,
		RetryStatuses: map[int]struct{}{
			420: {},
			429: {},
		},
		Delay: 150 * time.Millisecond,
	}

	limiter := round_trippers.NewLimiter(opts.Limit, opts.Burst)
	rateLimiter := &round_trippers.RateLimitTransport{
		Base:    rt,
		Limiter: limiter,
	}

	return &ProductService{
		http: &http.Client{
			Transport: rateLimiter,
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
	req = round_trippers.WithExternalRouteLabel(req, "GET /product/{sku}")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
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
		logger.ErrorwCtx(ctx, "Unexpected status", "path", path, "status", resp.Status)
		return nil, fmt.Errorf("product-service unexpected status %d", resp.StatusCode)
	}
}

func (c *ProductService) GetManyProductsBySkus(ctx context.Context, skus []uint64) ([]model.Product, error) {
	res := make([]model.Product, len(skus))
	if len(skus) == 0 {
		return res, nil
	}

	grp := errgroup.WithContext(ctx)
	var mu sync.Mutex

	for i, sku := range skus {
		i, sku := i, sku
		grp.Go(func(ctx context.Context) error {
			p, err := c.GetOneProductBySku(ctx, sku)
			if err != nil {
				return err
			}
			mu.Lock()
			res[i] = *p
			mu.Unlock()
			return nil
		})
	}

	if err := grp.Wait(); err != nil {
		return nil, err
	}

	return res, nil
}

func (c *ProductService) GetProducts(ctx context.Context, count int, startAfterSku uint64) ([]model.Product, error) {
	u := *c.baseURL
	u.Path = strings.TrimRight(c.baseURL.Path, "/") + "/product"

	q := u.Query()
	if count > 0 {
		q.Set("count", strconv.Itoa(count))
	}
	if startAfterSku > 0 {
		q.Set("start_after_sku", strconv.FormatUint(startAfterSku, 10))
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
		logger.ErrorwCtx(ctx, "Unexpected status", "path", u.String(), "status", resp.Status)
		return nil, fmt.Errorf("product-service unexpected status %d", resp.StatusCode)
	}

	var products []model.Product
	if err := json.NewDecoder(resp.Body).Decode(&products); err != nil {
		return nil, err
	}
	return products, nil
}
