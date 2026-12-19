package security

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

// FlexBool unmarshals JSON booleans (true/false) as well as HTML form string
// values ("true", "1", "on", "yes", "") sent by Inertia <Form> checkboxes.
type FlexBool bool

func (b *FlexBool) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		*b = false
		return nil
	}
	var native bool
	if err := json.Unmarshal(trimmed, &native); err == nil {
		*b = FlexBool(native)
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		return b.UnmarshalText([]byte(s))
	}
	var n int
	if err := json.Unmarshal(trimmed, &n); err == nil {
		*b = n != 0
		return nil
	}
	*b = false
	return nil
}

func (b *FlexBool) UnmarshalText(text []byte) error {
	switch strings.ToLower(strings.TrimSpace(string(text))) {
	case "1", "true", "on", "yes", "si", "sí":
		*b = true
	default:
		*b = false
	}
	return nil
}

// FlexInt unmarshals JSON numbers (587) as well as numeric strings ("587")
// sent by Inertia <Form> inputs.
type FlexInt int

func (i *FlexInt) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte(`""`)) {
		*i = 0
		return nil
	}
	var native int
	if err := json.Unmarshal(trimmed, &native); err == nil {
		*i = FlexInt(native)
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		return i.UnmarshalText([]byte(s))
	}
	return nil
}

func (i *FlexInt) UnmarshalText(text []byte) error {
	s := strings.TrimSpace(string(text))
	if s == "" {
		*i = 0
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return err
	}
	*i = FlexInt(n)
	return nil
}

// FlexInt64 unmarshals JSON integers as well as numeric strings sent by Inertia <Form> inputs.
type FlexInt64 int64

func (i *FlexInt64) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte(`""`)) {
		*i = 0
		return nil
	}
	var native int64
	if err := json.Unmarshal(trimmed, &native); err == nil {
		*i = FlexInt64(native)
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		return i.UnmarshalText([]byte(s))
	}
	return nil
}

func (i *FlexInt64) UnmarshalText(text []byte) error {
	s := strings.TrimSpace(string(text))
	if s == "" {
		*i = 0
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return err
	}
	*i = FlexInt64(n)
	return nil
}

// FlexFloat unmarshals JSON numbers as well as numeric strings sent by Inertia <Form> inputs.
type FlexFloat float64

func (f *FlexFloat) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) || bytes.Equal(trimmed, []byte(`""`)) {
		*f = 0
		return nil
	}
	var native float64
	if err := json.Unmarshal(trimmed, &native); err == nil {
		*f = FlexFloat(native)
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		return f.UnmarshalText([]byte(s))
	}
	return nil
}

func (f *FlexFloat) UnmarshalText(text []byte) error {
	s := strings.TrimSpace(string(text))
	if s == "" {
		*f = 0
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return err
	}
	*f = FlexFloat(v)
	return nil
}
