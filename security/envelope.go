package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

var (
	ErrInvalidEnvelope = errors.New("security: formato de sobre cifrado inválido")
	ErrUnknownKeyVer   = errors.New("security: versión de llave desconocida")

	reCURP   = regexp.MustCompile(`\b[A-Z]{4}\d{6}[HM][A-Z]{5}[0-9A-Z]\d\b`)
	reRFC    = regexp.MustCompile(`\b[A-ZÑ&]{3,4}\d{6}[0-9A-Z]{3}\b`)
	reNSS    = regexp.MustCompile(`\b\d{11}\b`)
	reBearer = regexp.MustCompile(`(?i)(Bearer\s+)[A-Za-z0-9._\-]+`)
	rePEM    = regexp.MustCompile(`(?s)-----BEGIN [A-Z ]+PRIVATE KEY-----.*?-----END [A-Z ]+PRIVATE KEY-----`)
)

func activeKeyVersion() string {
	v := strings.TrimSpace(os.Getenv("OMNIA_ENCRYPTION_KEY_VERSION"))
	if v == "" {
		return "v1"
	}
	return v
}

func keyRing() map[string][32]byte {
	ring := map[string][32]byte{}
	raw := strings.TrimSpace(os.Getenv("OMNIA_ENCRYPTION_KEYS"))
	if raw != "" {
		for _, pair := range strings.Split(raw, ",") {
			kv := strings.SplitN(strings.TrimSpace(pair), "=", 2)
			if len(kv) != 2 {
				continue
			}
			ver := strings.TrimSpace(kv[0])
			secret := strings.TrimSpace(kv[1])
			if ver != "" && secret != "" {
				ring[ver] = sha256.Sum256([]byte(secret))
			}
		}
	}
	if _, ok := ring["v1"]; !ok {
		fallback := strings.TrimSpace(os.Getenv("APP_KEY"))
		if fallback == "" {
			if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
				return map[string][32]byte{}
			}
			fallback = "omnia-clinical-local-dev-key"
		}
		ring["v1"] = sha256.Sum256([]byte(fallback))
	}
	return ring
}

// EncryptVersioned encrypts plaintext using AES-256-GCM with the active KEY_VERSION,
// producing `v<N>:<base64(nonce||ciphertext)>` for zero-downtime key rotation.
func EncryptVersioned(plaintext string) (string, error) {
	ver := activeKeyVersion()
	ring := keyRing()
	key, ok := ring[ver]
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrUnknownKeyVer, ver)
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), []byte(ver))
	return ver + ":" + base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptVersioned decrypts any supported key version (v1, v2, ...) in OMNIA_ENCRYPTION_KEYS.
func DecryptVersioned(envelope string) (string, error) {
	parts := strings.SplitN(strings.TrimSpace(envelope), ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", ErrInvalidEnvelope
	}
	ver := parts[0]
	ring := keyRing()
	key, ok := ring[ver]
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrUnknownKeyVer, ver)
	}
	raw, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	ns := gcm.NonceSize()
	if len(raw) < ns {
		return "", ErrInvalidEnvelope
	}
	plain, err := gcm.Open(nil, raw[:ns], raw[ns:], []byte(ver))
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

// NeedsRotation returns true when an encrypted envelope was sealed with an older key version.
func NeedsRotation(envelope string) bool {
	parts := strings.SplitN(strings.TrimSpace(envelope), ":", 2)
	if len(parts) != 2 {
		return true
	}
	return parts[0] != activeKeyVersion()
}

// RedactPII strips Mexican clinical/tax identifiers (CURP, RFC, NSS), Bearer tokens, and PEM keys from log strings.
func RedactPII(input string) string {
	out := rePEM.ReplaceAllString(input, "[REDACTED_PRIVATE_KEY]")
	out = reBearer.ReplaceAllString(out, "${1}[REDACTED_TOKEN]")
	out = reCURP.ReplaceAllString(out, "[REDACTED_CURP]")
	out = reRFC.ReplaceAllString(out, "[REDACTED_RFC]")
	out = reNSS.ReplaceAllString(out, "[REDACTED_NSS]")
	return out
}

var sensitiveFieldNames = map[string]bool{
	"password":            true,
	"password_cifrado":    true,
	"llave_privada_pem":   true,
	"curp":                true,
	"rfc":                 true,
	"nss":                 true,
	"pin_asistencia_hash": true,
	"access_token":        true,
	"authorization":       true,
	"secret":              true,
}

// RedactMap returns a shallow sanitized copy safe for structured logging.
func RedactMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		if sensitiveFieldNames[strings.ToLower(k)] {
			out[k] = "[REDACTED]"
			continue
		}
		if s, ok := v.(string); ok {
			out[k] = RedactPII(s)
		} else {
			out[k] = v
		}
	}
	return out
}
