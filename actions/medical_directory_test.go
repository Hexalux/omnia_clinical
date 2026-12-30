package actions

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveAndResolveDirectoryPhoto(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("OMNIA_DIRECTORY_PHOTO_DIR", tmpDir)

	// Minimal valid PNG header
	pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 13, 'I', 'H', 'D', 'R'}
	urlPath, err := SaveDirectoryPhoto(4, 12, pngBytes)
	if err != nil {
		t.Fatalf("SaveDirectoryPhoto PNG failed: %v", err)
	}
	if !strings.HasPrefix(urlPath, "/directorio/fotos/doc_4_12_") || !strings.HasSuffix(urlPath, ".png") {
		t.Fatalf("unexpected urlPath: %q", urlPath)
	}

	filename := strings.TrimPrefix(urlPath, "/directorio/fotos/")
	diskPath, mime, err := ResolveDirectoryPhotoPath(filename)
	if err != nil {
		t.Fatalf("ResolveDirectoryPhotoPath failed: %v", err)
	}
	if mime != "image/png" {
		t.Fatalf("expected image/png, got %q", mime)
	}
	if _, err := os.Stat(diskPath); err != nil {
		t.Fatalf("saved file missing on disk: %v", err)
	}

	// Reject path traversal
	if _, _, err := ResolveDirectoryPhotoPath("../" + filepath.Base(diskPath)); err == nil {
		t.Fatal("expected path traversal filename to be rejected")
	}

	// Reject non-image payload
	if _, err := SaveDirectoryPhoto(4, 12, []byte("<html><script>alert(1)</script></html>")); err == nil {
		t.Fatal("expected non-image payload to be rejected")
	}

	// Reject oversized payload (> 2 MB)
	big := make([]byte, maxDirectoryPhotoBytes+10)
	copy(big, pngBytes)
	if _, err := SaveDirectoryPhoto(4, 12, big); err == nil {
		t.Fatal("expected oversized photo to be rejected")
	}
}
