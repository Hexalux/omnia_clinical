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
		switch strings.ToLower(strings.TrimSpace(s)) {
		case "1", "true", "on", "yes", "si", "sí":
			*b = true
		default:
			*b = false
		}
		return nil
	}
	var n int
	if err := json.Unmarshal(trimmed, &n); err == nil {
		*b = n != 0
		return nil
	}
	*b = false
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
		s = strings.TrimSpace(s)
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
	return nil
}
