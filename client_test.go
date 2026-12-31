package tennisdatabaseapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// The answers come from a server on this machine, so the tests need no network and no key.
type answer struct {
	status int
	body   string
	header map[string]string
}

type fake struct {
	*Client
	asked []*http.Request
}

func (f *fake) urls() []string {
	var all []string
	for _, r := range f.asked {
		all = append(all, r.URL.RequestURI())
	}
	return all
}

// serve gives these answers in turn, and the last one from then on. Status 0 is a lost connection.
func serve(t *testing.T, answers ...answer) *fake {
	t.Helper()
	f := &fake{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.asked = append(f.asked, r)
		a := answers[min(len(f.asked), len(answers))-1]
		if a.status == 0 {
			panic(http.ErrAbortHandler)
		}
		for k, v := range a.header {
			w.Header().Set(k, v)
		}
		w.WriteHeader(a.status)
		fmt.Fprint(w, a.body)
	}))
	t.Cleanup(s.Close)
	f.Client = NewClient("test-key", WithBaseURL(s.URL), WithMaxRetryDelay(40*time.Millisecond))
	return f
}

func ok(data, meta string) answer {
	return answer{200, `{"data":` + data + `,"meta":` + meta + `}`, nil}
}

func no(status int, code string) answer {
	return answer{status, fmt.Sprintf(`{"error":{"code":%q,"message":"Said so.","request_id":"req_1","plan_needed":["pro","max"]}}`, code), nil}
}

var ctx = context.Background()

func equal(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: got %v, want %v", what, got, want)
	}
}

func numbers(rows []Row) []int {
	var n []int
	for _, r := range rows {
		n = append(n, r.Int("n"))
	}
	return n
}

func TestAnswer(t *testing.T) {
	c := serve(t, answer{200, `{"data":{"name":"Müller","in":{"n":4,"half":2.5,"yes":true,"no":null},"list":[{"n":1},{"n":2}]},"meta":{"count":2}}`, map[string]string{"X-Ratelimit-Remaining": "9", "x-quota-remaining": "49"}})
	equal(t, "limits before a call", c.Limits(), NewClient("k").Limits())
	r, err := c.Matches.LiveMatch(ctx, "id_1")
	if err != nil {
		t.Fatal(err)
	}
	row := r.Row()
	equal(t, "text", []string{row.String("name"), row.String("in.n"), row.String("in.half"), row.String("in.yes"), row.String("in.no"), row.String("no.such")}, []string{"Müller", "4", "2.5", "true", "", ""})
	equal(t, "numbers", []any{row.Int("in.n"), row.Float("in.half"), row.Bool("in.yes"), row.Int("in.no"), row.Row("in").Int("n")}, []any{4, 2.5, true, 0, 4})
	equal(t, "has", []bool{row.Has("in.n"), row.Has("in.no"), row.Has("name.x")}, []bool{true, false, false})
	equal(t, "a list inside", numbers(row.Rows("list")), []int{1, 2})
	equal(t, "meta", r.Meta.Int("count"), 2)
	var own struct{ Name string }
	if err := r.Decode(&own); err != nil || own.Name != "Müller" {
		t.Error("Decode:", own, err)
	}
	equal(t, "limits", []int{c.Limits().Remaining, c.Limits().QuotaRemaining, c.Limits().Limit}, []int{9, 49, -1})
	equal(t, "key", c.asked[0].Header.Get("Authorization"), "Bearer test-key")
	if s := fmt.Sprintf("%v %+v %#v", c.Client, c.Client, c.Client); strings.Contains(s, "test-key") {
		t.Error("the key shows in", s)
	}
}

func TestAddress(t *testing.T) {
	c := serve(t, ok("[]", "{}"))
	if _, err := c.Get(ctx, "/any/{id}", Params{"id": "a/b c", "from": time.Date(2026, 1, 2, 23, 0, 0, 0, time.UTC), "women": false, "line": 6.5, "many": []string{"a", "b"}, "none": nil, "n": 100000}); err != nil {
		t.Fatal(err)
	}
	equal(t, "address", c.urls(), []string{"/any/a%2Fb%20c?from=2026-01-02&line=6.5&many=a%2Cb&n=100000&women=false"})
	if _, err := c.Matches.LiveMatch(ctx, ""); err == nil || len(c.asked) != 1 {
		t.Error("an empty id was sent")
	}
}

func TestPaging(t *testing.T) {
	pages := []answer{ok(`[{"n":1},{"n":2}]`, `{"next_cursor":"b"}`), ok(`[{"n":3}]`, `{"next_cursor":"c"}`), ok(`[{"n":4}]`, `{"next_cursor":null}`)}
	c := serve(t, pages...)
	r, err := c.Matches.OnDay(ctx, &MatchesOnDayParams{From: "2026-01-01"})
	if err != nil {
		t.Fatal(err)
	}
	all, err := r.Collect(ctx, 0)
	equal(t, "every row", numbers(all), []int{1, 2, 3, 4})
	equal(t, "error", err, nil)
	equal(t, "second page", c.urls()[1], "/v1/matches?cursor=b&from=2026-01-01")

	c = serve(t, pages...)
	r, _ = c.Matches.OnDay(ctx, nil)
	some, _ := r.Collect(ctx, 2)
	equal(t, "stops where it is told to", []int{len(some), len(c.asked)}, []int{2, 1})

	c = serve(t, ok(`[{"n":1}]`, `{"next_cursor":"y"}`), ok(`[]`, `{"next_cursor":"y"}`))
	r, _ = c.Matches.OnDay(ctx, nil)
	all, _ = r.Collect(ctx, 0)
	equal(t, "a cursor that never moves on", []int{len(all), len(c.asked)}, []int{1, 2})

	c = serve(t, ok(`{"total":2,"weeks":[{"n":1}]}`, `{"next_cursor":"b"}`), ok(`{"total":2,"weeks":[{"n":2}]}`, `{}`))
	r, _ = c.Get(ctx, "/v1/any", nil)
	all, _ = r.Collect(ctx, 0)
	equal(t, "rows beside other details", numbers(all), []int{1, 2})

	c = serve(t, pages[0], no(404, "gone"))
	r, _ = c.Matches.OnDay(ctx, nil)
	all, err = r.Collect(ctx, 0)
	if len(all) != 2 || !errors.Is(err, ErrNotFound) {
		t.Error("an error on the second page:", all, err)
	}
}
func TestTimesAndPlaces(t *testing.T) {
	c := serve(t, ok("[]", "{}"))
	at := time.Date(2026, 1, 2, 6, 30, 0, 0, time.FixedZone("", 7*3600))
	if _, err := c.Database.Changes(ctx, &DatabaseChangesParams{Since: Moment(at)}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Players.HeadToHead(ctx, "pl_a", "pl_b", nil); err != nil {
		t.Fatal(err)
	}
	equal(t, "a moment goes in UTC, and two players each in their place", []string{c.urls()[0], c.asked[1].URL.Path}, []string{"/v1/changes?since=2026-01-01T23%3A30%3A00Z", "/v1/h2h/pl_a/pl_b"})
}

func TestErrors(t *testing.T) {
	for _, x := range []struct {
		status int
		code   string
		is     error
	}{{401, "unauthorized", ErrAuthentication}, {402, "upgrade_required", ErrUpgradeRequired}, {404, "not_found", ErrNotFound}, {400, "bad_request", ErrInvalid}, {422, "invalid", ErrInvalid}, {429, "quota_exceeded", ErrQuotaExceeded}, {302, "moved", nil}} {
		c := serve(t, no(x.status, x.code))
		_, err := c.Markets.Accuracy(ctx)
		var e *APIError
		if !errors.As(err, &e) || (x.is != nil && !errors.Is(err, x.is)) || errors.Is(err, ErrServer) || len(c.asked) != 1 {
			t.Errorf("%d %s: %v after %d calls", x.status, x.code, err, len(c.asked))
			continue
		}
		equal(t, x.code, []any{e.Status, e.Code, e.Message, e.RequestID, e.PlanNeeded}, []any{x.status, x.code, "Said so.", "req_1", "pro, max"})
	}
}

func TestRetries(t *testing.T) {
	limited := no(429, "rate_limited")
	limited.header = map[string]string{"Retry-After": "0.01"}
	c := serve(t, limited, ok("[]", "{}"))
	if _, err := c.Markets.Accuracy(ctx); err != nil || len(c.asked) != 2 {
		t.Error("the minute's limit:", err, len(c.asked))
	}
	limited.header = map[string]string{"Retry-After": "120"}
	c = serve(t, limited)
	if _, err := c.Markets.Accuracy(ctx); !errors.Is(err, ErrRateLimited) || errors.Is(err, ErrQuotaExceeded) || len(c.asked) != 1 {
		t.Error("a wait that is too long:", err, len(c.asked))
	}
	c = serve(t, answer{502, "<html>", nil}, answer{}, ok("[]", "{}"))
	if _, err := c.Markets.Accuracy(ctx); err != nil || len(c.asked) != 3 {
		t.Error("a server error and a lost connection:", err, len(c.asked))
	}
	c = serve(t, no(500, "oops"))
	if _, err := c.Markets.Accuracy(ctx); !errors.Is(err, ErrServer) || len(c.asked) != 3 {
		t.Error("a server that stays down:", err, len(c.asked))
	}
	c = serve(t, answer{})
	if _, err := c.Markets.Accuracy(ctx); !errors.Is(err, ErrNoAnswer) {
		t.Error("no answer at all:", err)
	}
	stopped, stop := context.WithCancel(ctx)
	stop()
	if _, err := c.Markets.Accuracy(stopped); !errors.Is(err, context.Canceled) {
		t.Error("a call that was called off:", err)
	}
}

func TestNothingToSayAboutAnAnswer(t *testing.T) {
	for _, meta := range []string{"[]", "null", "{}"} {
		r, err := serve(t, ok(`{"n":1}`, meta)).Markets.Accuracy(ctx)
		if err != nil || r.Row().Int("n") != 1 || r.Meta.String("next_cursor") != "" {
			t.Errorf("meta %s: %v", meta, err)
		}
	}
}

func TestNotTheAPI(t *testing.T) {
	for _, body := range []string{"<html>", "null", "[]", "{}"} {
		_, err := serve(t, answer{200, body, nil}).Markets.Accuracy(ctx)
		var e *APIError
		if !errors.As(err, &e) || e.Code != "bad_answer" {
			t.Errorf("%s: %v", body, err)
		}
	}
}

func TestKey(t *testing.T) {
	t.Setenv("TENNIS_API_KEY", "")
	if _, err := NewClient("").Markets.Accuracy(ctx); !errors.Is(err, ErrNoKey) || !strings.Contains(err.Error(), "https://tennisdatabaseapi.com/documentation/quick-start") {
		t.Error("a missing key:", err)
	}
	t.Setenv("TENNIS_API_KEY", " from-env ")
	equal(t, "from the environment", NewClient("").key, "from-env")
}

// Every call is made by its own path, with every parameter it takes, and none is missing from the list.
func TestEveryCall(t *testing.T) {
	text, err := os.ReadFile("testdata/endpoints.json")
	if err != nil {
		t.Fatal(err)
	}
	var list []struct {
		Call, Path string
		Required   []string
		Optional   map[string]string
	}
	if err := json.Unmarshal(text, &list); err != nil {
		t.Fatal(err)
	}
	c := serve(t, ok("[]", "{}"))
	var seen, has []string
	fillIn := func(v reflect.Value, name string) string {
		switch v.Kind() {
		case reflect.String:
			v.SetString("v-" + name)
		case reflect.Int:
			v.SetInt(int64(5 + len(name)))
		case reflect.Float64:
			v.SetFloat(0.5 + float64(len(name)))
		default:
			v.Set(reflect.ValueOf(Bool(false)))
			return "false"
		}
		return fmt.Sprint(v.Interface())
	}
	for _, e := range list {
		seen = append(seen, e.Call)
		group, name, _ := strings.Cut(e.Call, ".")
		m := reflect.ValueOf(c.Client).Elem().FieldByName(group).MethodByName(name)
		args := []reflect.Value{reflect.ValueOf(ctx)}
		path, query := e.Path, url.Values{}
		put := func(name, v string) {
			if strings.Contains(path, "{"+name+"}") {
				path = strings.Replace(path, "{"+name+"}", v, 1)
			} else {
				query.Set(name, v)
			}
		}
		for i, p := range e.Required {
			v := reflect.New(m.Type().In(i + 1)).Elem()
			put(p, fillIn(v, p))
			args = append(args, v)
		}
		if len(e.Optional) > 0 {
			v := reflect.New(m.Type().In(m.Type().NumIn() - 1).Elem())
			equal(t, e.Call+" options", v.Elem().NumField(), len(e.Optional))
			for field, p := range e.Optional {
				put(p, fillIn(v.Elem().FieldByName(field), p))
			}
			args = append(args, v)
		}
		if out := m.Call(args); !out[1].IsNil() {
			t.Fatal(e.Call, out[1])
		}
		u := c.asked[len(c.asked)-1].URL
		equal(t, e.Call, []any{u.Path, u.Query()}, []any{path, query})
	}
	v := reflect.ValueOf(c.Client).Elem()
	for i := range v.NumField() {
		if f := v.Type().Field(i); f.IsExported() {
			for j := range f.Type.NumMethod() {
				has = append(has, f.Name+"."+f.Type.Method(j).Name)
			}
		}
	}
	slices.Sort(seen)
	slices.Sort(has)
	equal(t, "every call", has, seen)
}
