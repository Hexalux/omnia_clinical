package clinicalpdf

import (
	"encoding/base64"
	"errors"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

// GenerateQRDataURL encodes content into a PNG QR code data URL suitable for embedding in PDF/HTML.
func GenerateQRDataURL(content string, size int) (string, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return "", errors.New("el contenido del código QR es obligatorio")
	}
	if size <= 0 {
		size = 180
	}
	pngBytes, err := qrcode.Encode(content, qrcode.Medium, size)
	if err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(pngBytes), nil
}
