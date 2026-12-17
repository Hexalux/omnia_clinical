package security

import "testing"

func TestJSONObjectToValues(t *testing.T) {
	values, ok := jsonObjectToValues([]byte(`{"name":"Ana","qty":1.50,"big":12345678901234567890,"on":true,"off":false,"none":null,"perms":["a","b"],"tags[]":["x"],"addr":{"city":"Mérida"}}`))
	if !ok {
		t.Fatal("expected a JSON object")
	}
	checks := map[string]string{
		"name": "Ana", "qty": "1.50", "big": "12345678901234567890", "on": "true", "off": "false",
		"perms": "a", "perms[]": "a", "tags": "x", "tags[]": "x", "addr[city]": "Mérida",
	}
	for k, want := range checks {
		if got := values.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	if got := values["perms"]; len(got) != 2 {
		t.Errorf("perms = %v, want 2 values", got)
	}
	if _, present := values["none"]; present {
		t.Error("null should not become a value")
	}
	if _, ok := jsonObjectToValues([]byte(`[1,2]`)); ok {
		t.Error("a JSON array is not an object")
	}
}
