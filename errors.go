package tennisdatabaseapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// What can go wrong. Use [errors.Is] to tell them apart, and [errors.As] with an [*APIError] for what the API said.
var (
	// ErrNoKey: nothing was sent.
	ErrNoKey = errors.New("tennisdatabaseapi: no API key: pass it to NewClient, or set TENNIS_API_KEY. Get a free key at https://tennisdatabaseapi.com/documentation/quick-start")
	// ErrAuthentication: no key, or one the API does not know.
	ErrAuthentication = errors.New("tennisdatabaseapi: the key is not recognised")
	// ErrUpgradeRequired: for the call, or for the dates asked for.
	ErrUpgradeRequired = errors.New("tennisdatabaseapi: a bigger plan is needed")
	// ErrNotFound: no such player, match, tournament or pair.
	ErrNotFound = errors.New("tennisdatabaseapi: not found")
	// ErrInvalid: the message names it.
	ErrInvalid = errors.New("tennisdatabaseapi: a parameter is not right")
	// ErrRateLimited: this minute, and the retries ran out.
	ErrRateLimited = errors.New("tennisdatabaseapi: too many calls")
	// ErrQuotaExceeded: the day's of a free key, or the month's of a plan.
	ErrQuotaExceeded = errors.New("tennisdatabaseapi: the calls are spent")
	// ErrServer: tried again first.
	ErrServer = errors.New("tennisdatabaseapi: something went wrong on the API's side")
	// ErrNoAnswer: tried again first.
	ErrNoAnswer = errors.New("tennisdatabaseapi: no answer came back")
)

// APIError is an error the API sent.
type APIError struct {
	Status     int           // the HTTP status
	Code       string        // the API's own word for it
	Message    string        // written for people
	RequestID  string        // quote it to support
	PlanNeeded string        // the plan that opens the call, when the plan is what is missing
	RetryAfter time.Duration // how long the API asks to wait, or 0
	Details    Row           // everything the API said about it
}

func (e *APIError) Error() string {
	s := "tennisdatabaseapi: " + e.Message
	if e.RequestID != "" {
		s += " (request " + e.RequestID + ")"
	}
	return s
}

// Is makes errors.Is work with the errors above.
func (e *APIError) Is(target error) bool { return slices.Contains(e.kinds(), target) }

func (e *APIError) kinds() []error {
	switch {
	case e.Status == 401:
		return []error{ErrAuthentication}
	case e.Status == 402 || e.Status == 403:
		return []error{ErrUpgradeRequired}
	case e.Status == 404 || e.Status == 410:
		return []error{ErrNotFound}
	case e.Status == 400 || e.Status == 422:
		return []error{ErrInvalid}
	case e.Status == 429 && e.Code == "quota_exceeded":
		return []error{ErrQuotaExceeded, ErrRateLimited}
	case e.Status == 429:
		return []error{ErrRateLimited}
	case e.Status >= 500:
		return []error{ErrServer}
	}
	return nil
}

func errorFrom(got *http.Response, body []byte) *APIError {
	var whole struct {
		Error json.RawMessage `json:"error"`
	}
	var d Row
	if json.Unmarshal(body, &whole) == nil {
		_ = json.Unmarshal(whole.Error, &d)
	}
	e := &APIError{Status: got.StatusCode, Code: d.String("code"), Message: d.String("message"), RequestID: d.String("request_id"), Details: d}
	if e.Code == "" {
		e.Code = "http_" + strconv.Itoa(e.Status)
	}
	if e.Message == "" {
		e.Message = fmt.Sprintf("The API answered HTTP %d.", e.Status)
	}
	if e.RequestID == "" {
		e.RequestID = got.Header.Get("X-Request-Id")
	}
	switch v := d["plan_needed"].(type) {
	case string:
		e.PlanNeeded = v
	case []any:
		names := make([]string, len(v))
		for i, p := range v {
			names[i] = fmt.Sprint(p)
		}
		e.PlanNeeded = strings.Join(names, ", ")
	}
	if s, err := strconv.ParseFloat(got.Header.Get("Retry-After"), 64); err == nil && s > 0 {
		e.RetryAfter = time.Duration(s * float64(time.Second))
	}
	return e
}
