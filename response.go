package tennisdatabaseapi

import (
	"context"
	"encoding/json"
	"iter"
	"maps"
	"net/http"
	"strconv"
	"strings"
)

// Response is one answer.
type Response struct {
	Data   json.RawMessage // what was asked for, as the API sent it
	Meta   Row             // what the API said about it: counts, paging and notes
	Header http.Header

	value  any
	client *Client
	path   string
	params Params
}

// Decode reads the answer into a type of your own.
func (r *Response) Decode(into any) error { return json.Unmarshal(r.Data, into) }

// Row gives an answer that is a single record. It is empty when the answer is a list.
func (r *Response) Row() Row {
	m, _ := r.value.(map[string]any)
	return m
}

// Rows gives the rows of this page, wherever the answer keeps them.
func (r *Response) Rows() []Row {
	if rows := toRows(r.value); rows != nil {
		return rows
	}
	for _, name := range []string{"weeks", "before_each_match", "matches"} {
		if rows := r.Row().Rows(name); rows != nil {
			return rows
		}
	}
	return nil
}

// Next asks for the page after this one. After the last page it gives nil and no error.
func (r *Response) Next(ctx context.Context) (*Response, error) {
	cursor := r.Meta.String("next_cursor")
	if cursor == "" {
		return nil, nil
	}
	params := maps.Clone(r.params)
	if params == nil {
		params = Params{}
	}
	delete(params, "page")
	params["cursor"] = cursor
	page, err := r.client.Get(ctx, r.path, params)
	if err != nil {
		return nil, err
	}
	// A cursor that never moves on must not loop for ever.
	if len(page.Rows()) == 0 && page.Meta.String("next_cursor") == cursor {
		return nil, nil
	}
	return page, nil
}

// Pages goes through this page and every one after it, each asked for as it is reached. An error comes last.
func (r *Response) Pages(ctx context.Context) iter.Seq2[*Response, error] {
	return func(yield func(*Response, error) bool) {
		for page := r; page != nil; {
			if !yield(page, nil) {
				return
			}
			next, err := page.Next(ctx)
			if err != nil {
				yield(nil, err)
				return
			}
			page = next
		}
	}
}

// All goes through the rows of every page, each page asked for as it is reached. An error comes last.
func (r *Response) All(ctx context.Context) iter.Seq2[Row, error] {
	return func(yield func(Row, error) bool) {
		for page, err := range r.Pages(ctx) {
			if err != nil {
				yield(nil, err)
				return
			}
			for _, row := range page.Rows() {
				if !yield(row, nil) {
					return
				}
			}
		}
	}
}

// Collect gives the first so many rows, asking for further pages as needed. With 0 it gives every row there is.
// After an error it gives the rows read before it too.
func (r *Response) Collect(ctx context.Context, most int) ([]Row, error) {
	var rows []Row
	for row, err := range r.All(ctx) {
		if err != nil {
			return rows, err
		}
		if rows = append(rows, row); len(rows) == most {
			break
		}
	}
	return rows, nil
}

// Row is one record. A dot in a name goes inside: String("winner.name"). A field that is missing or null gives an empty value,
// and Has tells the two apart.
type Row map[string]any

// Value gives a field as it is, or nil.
func (r Row) Value(name string) any {
	var v any = map[string]any(r)
	for _, part := range strings.Split(name, ".") {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[part]
	}
	return v
}

// Has says whether a field is there and is not null.
func (r Row) Has(name string) bool { return r.Value(name) != nil }

// String gives a field as text. A number or a yes or no is written out, and a list or a record gives "".
func (r Row) String(name string) string {
	switch v := r.Value(name).(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	}
	return ""
}

// Float gives a field as a number, or 0.
func (r Row) Float(name string) float64 {
	switch v := r.Value(name).(type) {
	case float64:
		return v
	case string:
		f, _ := strconv.ParseFloat(v, 64)
		return f
	}
	return 0
}

// Int gives a field as a whole number, or 0.
func (r Row) Int(name string) int { return int(r.Float(name)) }

// Bool gives a yes or no field, or false.
func (r Row) Bool(name string) bool {
	v, _ := r.Value(name).(bool)
	return v
}

// Row gives a record inside this one.
func (r Row) Row(name string) Row {
	m, _ := r.Value(name).(map[string]any)
	return m
}

// Rows gives a list of records inside this one.
func (r Row) Rows(name string) []Row { return toRows(r.Value(name)) }

func toRows(v any) []Row {
	list, ok := v.([]any)
	if !ok {
		return nil
	}
	rows := make([]Row, 0, len(list))
	for _, x := range list {
		if m, ok := x.(map[string]any); ok {
			rows = append(rows, m)
		}
	}
	return rows
}
