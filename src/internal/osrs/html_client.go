package osrs

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

var ErrHtmlClient = errors.New("html client error")

const maxHtmlResponseBytes = 2 << 20

type HtmlClientConfig struct {
	Host           string
	TimeoutMs      int
	Retries        int
	RetryWaitMs    int
	RetryMaxWaitMs int
}

type htmlClient struct {
	config HtmlClientConfig
	client *http.Client
}

func newHtmlClient(config HtmlClientConfig) *htmlClient {
	return &htmlClient{
		config: config,
		client: &http.Client{
			Timeout: time.Duration(config.TimeoutMs) * time.Millisecond,

			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (hc *htmlClient) get(ctx context.Context, route string, url string) (string, error) {
	attempt := 0
	for {
		body, retryable, err := hc.attempt(ctx, route, url)
		if err == nil {
			return body, nil
		}

		if !retryable || attempt >= hc.config.Retries {
			return "", err
		}

		select {
		case <-ctx.Done():
			return "", errors.Join(ErrHtmlClient, ctx.Err())
		case <-time.After(time.Duration(hc.computeWaitMs(attempt)) * time.Millisecond):
		}
		attempt++
	}
}

func (hc *htmlClient) attempt(ctx context.Context, route string, url string) (body string, retryable bool, err error) {
	start := time.Now()
	defer func() {
		outcome := "success"
		if err != nil {
			outcome = "error"
			if retryable {
				outcome = "retryable_error"
			}
		}
		recordHtmlRequest(route, outcome, time.Since(start))
	}()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", false, errors.Join(ErrHtmlClient, err)
	}

	response, err := hc.client.Do(request)
	if err != nil {
		return "", true, errors.Join(ErrHtmlClient, err)
	}
	defer func() {
		_ = response.Body.Close()
	}()

	if response.StatusCode >= 300 {
		return "", response.StatusCode >= 500, errors.Join(ErrHtmlClient,
			fmt.Errorf("unexpected status %d for %s", response.StatusCode, url))
	}

	bytes, err := io.ReadAll(io.LimitReader(response.Body, maxHtmlResponseBytes+1))
	if err != nil {
		return "", true, errors.Join(ErrHtmlClient, err)
	}

	if len(bytes) > maxHtmlResponseBytes {
		return "", false, errors.Join(ErrHtmlClient,
			fmt.Errorf("response from %s exceeded %d bytes", url, maxHtmlResponseBytes))
	}

	return string(bytes), false, nil
}

func (hc *htmlClient) computeWaitMs(attempt int) int {
	return int(math.Min(float64((attempt+1)*hc.config.RetryWaitMs), float64(hc.config.RetryMaxWaitMs)))
}
