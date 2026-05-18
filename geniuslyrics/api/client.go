package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	BaseURL          = "https://api.genius.com"
	PublicBaseURL    = "https://genius.com/api"
	DefaultTimeout   = 5 * time.Second
	DefaultSleepTime = 200 * time.Millisecond
	DefaultRetries   = 3
	defaultUserAgent = "geniuslyrics-go/1.0"
)

type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message == "" {
		return fmt.Sprintf("genius API error: status %d", e.StatusCode)
	}
	return fmt.Sprintf("genius API error: status %d: %s", e.StatusCode, e.Message)
}

type NotFoundError struct {
	Query string
	Type  string
}

func (e *NotFoundError) Error() string {
	if e == nil {
		return ""
	}
	if e.Type == "" {
		return fmt.Sprintf("not found: %s", e.Query)
	}
	return fmt.Sprintf("%s not found: %s", e.Type, e.Query)
}

type ScrapeError struct {
	URL string
	Err error
}

func (e *ScrapeError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err == nil {
		return fmt.Sprintf("failed to scrape %s", e.URL)
	}
	return fmt.Sprintf("failed to scrape %s: %v", e.URL, e.Err)
}

func (e *ScrapeError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

type Client struct {
	accessToken string
	httpClient  *http.Client
	baseURL     string
	sleepTime   time.Duration
	retries     int
	userAgent   string
	mu          sync.Mutex
	lastRequest time.Time
}

type ClientOption func(*Client)

func WithTimeout(d time.Duration) ClientOption {
	return func(c *Client) {
		if d < 0 {
			d = 0
		}
		c.httpClient.Timeout = d
	}
}

func WithSleepTime(d time.Duration) ClientOption {
	return func(c *Client) {
		if d < 0 {
			d = 0
		}
		c.sleepTime = d
	}
}

func WithRetries(n int) ClientOption {
	return func(c *Client) {
		if n < 0 {
			n = 0
		}
		c.retries = n
	}
}

func WithUserAgent(ua string) ClientOption {
	return func(c *Client) {
		if ua != "" {
			c.userAgent = ua
		}
	}
}

func NewClient(accessToken string, opts ...ClientOption) *Client {
	c := &Client{
		accessToken: accessToken,
		httpClient:  &http.Client{Timeout: DefaultTimeout},
		baseURL:     BaseURL,
		sleepTime:   DefaultSleepTime,
		retries:     DefaultRetries,
		userAgent:   defaultUserAgent,
	}

	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}

	return c
}

func (c *Client) throttle() {
	if c == nil || c.sleepTime <= 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.lastRequest.IsZero() {
		if remaining := c.sleepTime - time.Since(c.lastRequest); remaining > 0 {
			time.Sleep(remaining)
		}
	}
	c.lastRequest = time.Now()
}

func (c *Client) get(ctx context.Context, endpoint string, params map[string]string) (map[string]any, error) {
	if c == nil {
		return nil, errors.New("api client is nil")
	}
	return c.doGet(ctx, c.baseURL, endpoint, params)
}

func (c *Client) getPublic(ctx context.Context, endpoint string, params map[string]string) (map[string]any, error) {
	if c == nil {
		return nil, errors.New("api client is nil")
	}
	return c.doGet(ctx, PublicBaseURL, endpoint, params)
}

func (c *Client) doGet(ctx context.Context, baseURL, endpoint string, params map[string]string) (map[string]any, error) {
	requestURL, err := buildURL(baseURL, endpoint, params)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		c.throttle()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
		if err != nil {
			return nil, err
		}
		if c.accessToken != "" {
			req.Header.Set("Authorization", "Bearer "+c.accessToken)
		}
		if c.userAgent != "" {
			req.Header.Set("User-Agent", c.userAgent)
		}

		resp, err := c.httpClient.Do(req)
		if err != nil {
			lastErr = err
			if attempt < c.retries {
				continue
			}
			return nil, err
		}

		response, retry, err := parseResponse(resp)
		if err == nil {
			return response, nil
		}
		lastErr = err

		if !retry || attempt == c.retries {
			return nil, err
		}
	}

	if lastErr != nil {
		return nil, lastErr
	}
	return nil, errors.New("request failed")
}

func buildURL(baseURL, endpoint string, params map[string]string) (string, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return "", err
	}
	if endpoint == "" {
		endpoint = "/"
	}

	// ResolveReferenceは絶対パス(/foo)でbaseのパスを上書きするため直接結合する
	// 例: base="https://genius.com/api", endpoint="/search/artist"
	//   → ResolveReference: "https://genius.com/search/artist" (誤)
	//   → 直接結合:         "https://genius.com/api/search/artist" (正)
	u.Path = strings.TrimRight(u.Path, "/") + "/" + strings.TrimLeft(endpoint, "/")

	q := u.Query()
	for key, value := range params {
		if value != "" {
			q.Set(key, value)
		}
	}
	u.RawQuery = q.Encode()

	return u.String(), nil
}

type geniusEnvelope struct {
	Meta struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
	} `json:"meta"`
	Response map[string]any `json:"response"`
}

func parseResponse(resp *http.Response) (map[string]any, bool, error) {
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, shouldRetryStatus(resp.StatusCode), err
	}

	var env geniusEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		if shouldRetryStatus(resp.StatusCode) {
			return nil, true, fmt.Errorf("decode genius response: %w", err)
		}
		return nil, false, fmt.Errorf("decode genius response: %w", err)
	}

	status := env.Meta.Status
	if status == 0 {
		status = resp.StatusCode
	}

	if status != http.StatusOK {
		return nil, shouldRetryStatus(status), &APIError{
			StatusCode: status,
			Message:    env.Meta.Message,
		}
	}

	if env.Response == nil {
		env.Response = map[string]any{}
	}
	return env.Response, false, nil
}

func shouldRetryStatus(status int) bool {
	return status == http.StatusTooManyRequests || (status >= 500 && status <= 599)
}

func intParam(n int) string {
	if n <= 0 {
		return ""
	}
	return strconv.Itoa(n)
}
