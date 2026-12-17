package security

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/web"
)

// maxJSONFormBytes bounds how much of a JSON body is copied into the form values.
const maxJSONFormBytes = 10 << 20

// JSONFormValues makes r.FormValue work for JSON request bodies.
//
// The panel's Inertia <Form> components post application/json, but most web handlers read
// their fields with r.FormValue, which only parses form-encoded and multipart bodies. Without
// this, those handlers receive empty values and silently save nothing. The middleware copies a
// JSON object's fields into r.PostForm and r.Form (as a form-encoded body would have them) and
// leaves the body readable for handlers that bind JSON themselves.
type JSONFormValues struct{}

func (JSONFormValues) Handle(r *web.Request, next web.Next) *web.Response {
	if r.Request != nil && hasBody(r.Method) && r.Body != nil && r.Body != http.NoBody && r.PostForm == nil && r.IsJSON() {
		if raw, err := io.ReadAll(io.LimitReader(r.Body, maxJSONFormBytes+1)); err == nil {
			_ = r.Body.Close()
			r.Body = io.NopCloser(bytes.NewReader(raw))
			if len(raw) <= maxJSONFormBytes {
				if values, ok := jsonObjectToValues(raw); ok {
					r.PostForm = values
					form := url.Values{}
					for k, v := range values {
						form[k] = append(form[k], v...)
					}
					for k, v := range r.URL.Query() {
						form[k] = append(form[k], v...)
					}
					r.Form = form
				}
			}
		}
	}
	return next(r)
}

func hasBody(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

// jsonObjectToValues flattens a JSON object into form values. Nested objects use bracket keys
// (a[b]); arrays are stored under both the plain key and key[] so either spelling reads them.
func jsonObjectToValues(raw []byte) (url.Values, bool) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var obj map[string]any
	if err := dec.Decode(&obj); err != nil || obj == nil {
		return nil, false
	}
	values := url.Values{}
	for k, v := range obj {
		addJSONValue(values, k, v)
	}
	return values, true
}

func addJSONValue(values url.Values, key string, v any) {
	switch t := v.(type) {
	case nil:
		return
	case string:
		values.Add(key, t)
	case json.Number:
		values.Add(key, t.String())
	case bool:
		if t {
			values.Add(key, "true")
		} else {
			values.Add(key, "false")
		}
	case []any:
		base := strings.TrimSuffix(key, "[]")
		for _, item := range t {
			switch item.(type) {
			case map[string]any, []any:
				continue
			}
			addJSONValue(values, base, item)
			addJSONValue(values, base+"[]", item)
		}
	case map[string]any:
		for k, item := range t {
			addJSONValue(values, key+"["+k+"]", item)
		}
	}
}
