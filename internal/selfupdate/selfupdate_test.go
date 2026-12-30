package selfupdate

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestIsNewerVersionTrue(t *testing.T) {
	newer, err := isNewerVersion("0.5.0", "0.4.2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !newer {
		t.Fatal("expected 0.5.0 to be newer than 0.4.2")
	}
}

func TestIsNewerVersionFalseWhenEqual(t *testing.T) {
	newer, err := isNewerVersion("0.4.2", "0.4.2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if newer {
		t.Fatal("expected equal versions not to be reported as newer")
	}
}

func TestIsNewerVersionFalseWhenOlder(t *testing.T) {
	newer, err := isNewerVersion("0.4.0", "0.4.2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if newer {
		t.Fatal("expected an older version not to be reported as newer")
	}
}

func TestIsNewerVersionNumericNotLexicographic(t *testing.T) {
	// A plain string compare would wrongly think "0.9.0" > "0.10.0".
	newer, err := isNewerVersion("0.10.0", "0.9.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !newer {
		t.Fatal("expected 0.10.0 to be newer than 0.9.0 (numeric compare, not lexicographic)")
	}
}

func TestIsNewerVersionHandlesVPrefix(t *testing.T) {
	newer, err := isNewerVersion("v0.5.0", "0.4.2")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !newer {
		t.Fatal("expected a leading 'v' to be tolerated")
	}
}

func TestCheckForUpdateReportsAvailable(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"version":"0.6.0","download_url":"https://example.com/app.exe","sha256":"abc","notes":"new stuff"}`))
	}))
	defer srv.Close()

	result, err := CheckForUpdate(srv.URL, "0.5.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Available {
		t.Fatal("expected an update to be reported available")
	}
	if result.Latest.Version != "0.6.0" {
		t.Fatalf("unexpected latest version: %q", result.Latest.Version)
	}
}

func TestCheckForUpdateReportsUpToDate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"version":"0.5.0","download_url":"https://example.com/app.exe"}`))
	}))
	defer srv.Close()

	result, err := CheckForUpdate(srv.URL, "0.5.0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Available {
		t.Fatal("expected no update to be reported when already up to date")
	}
}

func TestDownloadVerifiesChecksum(t *testing.T) {
	payload := []byte("fake-exe-contents")
	sum := sha256.Sum256(payload)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(payload)
	}))
	defer srv.Close()

	path, err := Download(Info{DownloadURL: srv.URL, SHA256: hex.EncodeToString(sum[:])})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer os.Remove(path)

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading downloaded file: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("downloaded content mismatch: got %q", got)
	}
}

func TestDownloadRejectsBadChecksum(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("fake-exe-contents"))
	}))
	defer srv.Close()

	_, err := Download(Info{DownloadURL: srv.URL, SHA256: "0000000000000000000000000000000000000000000000000000000000000000"})
	if err == nil {
		t.Fatal("expected a checksum mismatch to be reported as an error")
	}
}

func TestDownloadRequiresURL(t *testing.T) {
	_, err := Download(Info{})
	if err == nil {
		t.Fatal("expected an error when no download URL is given")
	}
}
