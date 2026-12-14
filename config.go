package podcastdata

import "time"

// Version is the version of this library.
const Version = "1.0.0"

const (
	defaultBaseURL    = "https://api.podcastdataapi.com"
	defaultTimeout    = 60000 * time.Millisecond
	defaultMaxRetries = 2
	retryAfterCap     = 60 * time.Second
	apiKeyEnv         = "PODCASTDATA_API_KEY"
	userAgentPrefix   = "CambrixAPI-Podcast"
)

// WithAPIKey sets the API key. Defaults to the PODCASTDATA_API_KEY environment variable.
func WithAPIKey(key string) Option { return func(s *settings) { s.apiKey = key } }

// WithBaseURL overrides https://api.podcastdataapi.com.
func WithBaseURL(baseURL string) Option { return func(s *settings) { s.baseURL = baseURL } }

// WithTimeout sets how long one request attempt may take. Default 60 seconds. It must be positive;
// NewClient returns an error otherwise.
func WithTimeout(timeout time.Duration) Option { return func(s *settings) { s.timeout = timeout } }

// WithMaxRetries sets the retries after a connection error, timeout, 408, 429 rate limit or 5xx. Default 2;
// 0 turns retries off.
func WithMaxRetries(retries int) Option { return func(s *settings) { s.maxRetries = retries } }
