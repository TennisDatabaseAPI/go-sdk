package tennisdatabaseapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Version is the version of this package.
const Version = "1.0.0"

// BaseURL is where the Tennis Database API answers.
const BaseURL = "https://api.tennisdatabaseapi.com"

// Client asks the Tennis Database API. Make one with [NewClient] and share it: it is safe to use from many goroutines at once.
// Every endpoint hangs off one of the services below, and [Client.Get] reaches any path directly.
type Client struct {
	Matches     *MatchesService
	Players     *PlayersService
	Rankings    *RankingsService
	Tournaments *TournamentsService
	Doubles     *DoublesService
	Markets     *MarketsService
	Records     *RecordsService
	Database    *DatabaseService
	Account     *AccountService

	key        string
	baseURL    string
	http       *http.Client
	maxRetries int
	maxDelay   time.Duration

	mu     sync.Mutex
	limits Limits
}

// service is what every group of calls has: the client it asks through.
type service struct{ c *Client }

// Option changes one setting of a [Client].
type Option func(*Client)

// WithTimeout sets how long one call may take. It is 30 seconds when left out.
func WithTimeout(d time.Duration) Option { return func(c *Client) { c.http.Timeout = d } }

// WithMaxRetries sets how often a call is tried again after the minute's limit, a server error or a lost connection.
// It is 2 when left out, and 0 turns it off.
func WithMaxRetries(n int) Option { return func(c *Client) { c.maxRetries = max(0, n) } }

// WithMaxRetryDelay sets the longest wait before another try. A longer one is an error instead. It is a minute when left out.
func WithMaxRetryDelay(d time.Duration) Option { return func(c *Client) { c.maxDelay = d } }

// WithTransport sends the calls through a transport of your own, such as one that logs or keeps answers.
func WithTransport(t http.RoundTripper) Option { return func(c *Client) { c.http.Transport = t } }

// WithBaseURL asks another address, such as a test server.
func WithBaseURL(u string) Option { return func(c *Client) { c.baseURL = strings.TrimRight(u, "/") } }

// NewClient makes a client. With an empty key it reads the environment variable TENNIS_API_KEY.
// Without either, every call gives [ErrNoKey]. Get a free key at https://tennisdatabaseapi.com/documentation/quick-start
func NewClient(key string, options ...Option) *Client {
	if key = strings.TrimSpace(key); key == "" {
		key = strings.TrimSpace(os.Getenv("TENNIS_API_KEY"))
	}
	c := &Client{key: key, baseURL: BaseURL, maxRetries: 2, maxDelay: time.Minute, http: &http.Client{
		Timeout: 30 * time.Second,
		// A redirect is never followed, so the key only ever goes to the API.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
	s := service{c}
	c.Matches = &MatchesService{s}
	c.Players = &PlayersService{s}
	c.Rankings = &RankingsService{s}
	c.Tournaments = &TournamentsService{s}
	c.Doubles = &DoublesService{s}
	c.Markets = &MarketsService{s}
	c.Records = &RecordsService{s}
	c.Database = &DatabaseService{s}
	c.Account = &AccountService{s}
	c.limits = limitsFrom(nil)
	for _, o := range options {
		o(c)
	}
	return c
}

// String says where the client asks, and never shows the key.
func (c *Client) String() string { return "tennisdatabaseapi.Client(" + c.baseURL + ")" }

// GoString is what %#v prints. It never shows the key.
func (c *Client) GoString() string { return c.String() }

// Limits is what an answer said about your limits. A figure the API did not give is -1.
type Limits struct {
	Limit          int // calls a minute
	Remaining      int // calls left this minute
	Reset          int // when the minute starts again, as the API sent it
	QuotaRemaining int // calls left today on a free key, or this month on a plan
}

// Limits gives the limits as the last answer reported them. Before the first call every figure is -1.
func (c *Client) Limits() Limits {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.limits
}

func limitsFrom(h http.Header) Limits {
	n := func(name string) int {
		if v, err := strconv.Atoi(h.Get(name)); err == nil {
			return v
		}
		return -1
	}
	return Limits{n("x-ratelimit-limit"), n("x-ratelimit-remaining"), n("x-ratelimit-reset"), n("x-quota-remaining")}
}

// Moment writes a time as the moment the API reads, in UTC, such as 2026-01-31T19:00:00Z.
func Moment(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// Day writes a time as the day the API reads, such as 2026-01-31.
func Day(t time.Time) string { return t.Format("2006-01-02") }

// Bool gives a pointer to true or false, for the filters that can be either or left out.
func Bool(v bool) *bool { return &v }

// Params are the parameters of a call made with [Client.Get].
type Params map[string]any

// Get asks for any path of the API. Names in braces are filled from the parameters, and nil is never sent.
func (c *Client) Get(ctx context.Context, path string, params Params) (*Response, error) {
	address, err := c.address(path, params)
	if err != nil {
		return nil, err
	}
	if c.key == "" {
		return nil, ErrNoKey
	}
	for attempt := 0; ; attempt++ {
		r, err := c.ask(ctx, address)
		if err == nil {
			r.client, r.path, r.params = c, path, params
			return r, nil
		}
		wait, again := c.retryIn(err, attempt)
		if !again || ctx.Err() != nil {
			return nil, err
		}
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return nil, errors.Join(ctx.Err(), err)
		case <-t.C:
		}
	}
}

var braces = regexp.MustCompile(`\{(\w+)\}`)

func (c *Client) address(path string, params Params) (string, error) {
	var missing error
	used := map[string]bool{}
	path = braces.ReplaceAllStringFunc(path, func(m string) string {
		name := m[1 : len(m)-1]
		used[name] = true
		v := text(params[name])
		if v == "" && missing == nil {
			missing = fmt.Errorf("tennisdatabaseapi: %s is required for this call", name)
		}
		return url.PathEscape(v)
	})
	query := url.Values{}
	for name, v := range params {
		if !used[name] && v != nil {
			query.Set(name, text(v))
		}
	}
	address := c.baseURL + "/" + strings.TrimLeft(path, "/")
	if len(query) > 0 {
		address += "?" + query.Encode()
	}
	return address, missing
}

func text(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	case time.Time:
		return Day(v)
	case []string:
		return strings.Join(v, ",")
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

func (c *Client) ask(ctx context.Context, address string) (*Response, error) {
	q, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	q.Header.Set("Authorization", "Bearer "+c.key)
	q.Header.Set("Accept", "application/json")
	q.Header.Set("User-Agent", "tennisdatabaseapi-go/"+Version+" "+runtime.Version())
	got, err := c.http.Do(q)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoAnswer, err)
	}
	defer got.Body.Close()
	body, err := io.ReadAll(got.Body)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoAnswer, err)
	}
	c.mu.Lock()
	c.limits = limitsFrom(got.Header)
	c.mu.Unlock()
	if got.StatusCode >= 300 {
		return nil, errorFrom(got, body)
	}
	r := &Response{Header: got.Header}
	var whole struct {
		Data json.RawMessage `json:"data"`
		Meta json.RawMessage `json:"meta"`
	}
	if json.Unmarshal(body, &whole) != nil || whole.Data == nil || json.Unmarshal(whole.Data, &r.value) != nil {
		return nil, &APIError{Status: got.StatusCode, Code: "bad_answer", Message: fmt.Sprintf("The API sent an answer this client could not read (HTTP %d).", got.StatusCode)}
	}
	r.Data = whole.Data
	// Without anything to say about an answer, some calls send an empty list here.
	if json.Unmarshal(whole.Meta, &r.Meta) != nil {
		r.Meta = nil
	}
	return r, nil
}

// retryIn gives the wait before another try. There is none for a spent allowance, a bad request or a missing plan.
func (c *Client) retryIn(err error, attempt int) (time.Duration, bool) {
	if attempt >= c.maxRetries || errors.Is(err, ErrQuotaExceeded) || !(errors.Is(err, ErrRateLimited) || errors.Is(err, ErrServer) || errors.Is(err, ErrNoAnswer)) {
		return 0, false
	}
	var e *APIError
	if errors.As(err, &e) && e.RetryAfter > 0 {
		return e.RetryAfter, e.RetryAfter <= c.maxDelay
	}
	wait := time.Duration(float64(500*time.Millisecond) * float64(int(1)<<min(attempt, 20)) * (1 + rand.Float64()/4))
	return min(wait, c.maxDelay), true
}
