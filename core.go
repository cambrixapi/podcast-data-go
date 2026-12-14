package podcastdata

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type settings struct {
	apiKey     string
	baseURL    string
	timeout    time.Duration
	maxRetries int
	httpClient *http.Client
}

// Option configures a Client.
type Option func(*settings)

// WithHTTPClient sets the http.Client used for requests. Redirects are never followed automatically. A nil client is ignored.
func WithHTTPClient(client *http.Client) Option {
	return func(s *settings) {
		if client != nil {
			s.httpClient = client
		}
	}
}

func headerSafe(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < 0x21 || value[i] > 0x7e {
			return false
		}
	}
	return value != ""
}

// Ptr returns a pointer to v, for optional parameters.
func Ptr[T any](v T) *T { return &v }

// String returns a pointer to v.
func String(v string) *string { return &v }

// Int returns a pointer to v.
func Int(v int64) *int64 { return &v }

// Bool returns a pointer to v.
func Bool(v bool) *bool { return &v }

type secret string

func (secret) String() string   { return "[redacted]" }
func (secret) GoString() string { return "[redacted]" }

type core struct {
	apiKey     secret
	baseURL    *url.URL
	timeout    time.Duration
	maxRetries int
	http       *http.Client
	userAgent  string
}

type request struct {
	method string
	path   string
	query  url.Values
	body   any
}

func newCore(options []Option) (*core, error) {
	s := settings{
		apiKey:     os.Getenv(apiKeyEnv),
		baseURL:    defaultBaseURL,
		timeout:    defaultTimeout,
		maxRetries: defaultMaxRetries,
		httpClient: http.DefaultClient,
	}
	for _, option := range options {
		option(&s)
	}
	if s.apiKey == "" {
		return nil, fmt.Errorf("podcastdata: missing API key: use WithAPIKey or set %s", apiKeyEnv)
	}
	if !headerSafe(s.apiKey) {
		return nil, errors.New("podcastdata: the API key has spaces, line breaks or other characters an HTTP header cannot carry")
	}
	if s.timeout <= 0 {
		return nil, errors.New("podcastdata: the timeout must be positive")
	}
	if s.maxRetries < 0 {
		return nil, errors.New("podcastdata: maxRetries must be 0 or more")
	}
	base, err := url.Parse(strings.TrimRight(s.baseURL, "/"))
	if err != nil {
		return nil, fmt.Errorf("podcastdata: invalid base URL: %w", err)
	}
	httpClient := *s.httpClient
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &core{
		apiKey:     secret(s.apiKey),
		baseURL:    base,
		timeout:    s.timeout,
		maxRetries: s.maxRetries,
		http:       &httpClient,
		userAgent:  fmt.Sprintf("%s/%s go/%s", userAgentPrefix, Version, strings.TrimPrefix(runtime.Version(), "go")),
	}, nil
}

func backoff(attempt int) time.Duration {
	ms := math.Min(500*math.Pow(2, float64(attempt)), 8000) * (1 - rand.Float64()*0.25)
	return time.Duration(ms) * time.Millisecond
}

func retryAfter(header http.Header) (time.Duration, bool) {
	value := header.Get("Retry-After")
	if value == "" {
		return 0, false
	}
	if seconds, err := strconv.ParseFloat(value, 64); err == nil {
		if math.IsNaN(seconds) || seconds <= 0 {
			return 0, true
		}
		if math.IsInf(seconds, 1) || seconds > retryAfterCap.Seconds() {
			return retryAfterCap + time.Second, true
		}
		return time.Duration(seconds * float64(time.Second)), true
	}
	if date, err := http.ParseTime(value); err == nil {
		wait := time.Until(date)
		if wait < 0 {
			wait = 0
		}
		return wait, true
	}
	return 0, false
}

func shouldRetry(err *Error) bool {
	if err.Status == http.StatusTooManyRequests {
		return err.Code != "quota_exceeded"
	}
	return err.Status == http.StatusRequestTimeout || err.Status >= 500
}

func sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *core) attempt(ctx context.Context, method, target string, body []byte) (int, http.Header, []byte, error) {
	attemptCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(attemptCtx, method, target, reader)
	if err != nil {
		return 0, nil, nil, err
	}
	req.Header.Set("X-API-KEY", string(c.apiKey))
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	classify := func(err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(attemptCtx.Err(), context.DeadlineExceeded) {
			return &APITimeoutError{Err: err}
		}
		return &APIConnectionError{Err: err}
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, nil, classify(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, nil, classify(err)
	}
	return resp.StatusCode, resp.Header, data, nil
}

func (c *core) do(ctx context.Context, r request, out any) error {
	target := c.baseURL.String() + r.path
	if encoded := r.query.Encode(); encoded != "" {
		target += "?" + encoded
	}
	var body []byte
	if r.body != nil {
		encoded, err := json.Marshal(r.body)
		if err != nil {
			return err
		}
		body = encoded
	}
	redirected := false
	for attempt := 0; ; attempt++ {
		status, header, data, err := c.attempt(ctx, r.method, target, body)
		if err != nil {
			var connection *APIConnectionError
			if errors.As(err, &connection) && attempt < c.maxRetries {
				if err := sleep(ctx, backoff(attempt)); err != nil {
					return err
				}
				continue
			}
			return err
		}
		if status == http.StatusPermanentRedirect && !redirected {
			if location, err := c.baseURL.Parse(header.Get("Location")); err == nil && header.Get("Location") != "" &&
				location.Scheme == c.baseURL.Scheme && location.Host == c.baseURL.Host {
				target = location.String()
				redirected = true
				attempt--
				continue
			}
		}
		if status >= 200 && status < 300 {
			if err := json.Unmarshal(data, out); err != nil {
				return &Error{Status: status, Header: header, Message: fmt.Sprintf("HTTP %d: the response body is not valid JSON", status)}
			}
			return nil
		}
		apiErr := newError(status, data, header)
		if shouldRetry(apiErr) && attempt < c.maxRetries {
			wait, ok := retryAfter(header)
			if ok && wait > retryAfterCap {
				return apiErr
			}
			if !ok {
				wait = backoff(attempt)
			}
			if err := sleep(ctx, wait); err != nil {
				return err
			}
			continue
		}
		return apiErr
	}
}
