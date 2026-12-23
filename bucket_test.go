package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestSignedStorage(t *testing.T) {
	dir := t.TempDir()
	local, stop, err := startBucket(dir, "127.0.0.1:0", "testuser", "test-secret")
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	front := httptest.NewUnstartedServer(nil)
	front.Config.Handler = gateway(local, front.Listener.Addr().String())
	front.StartTLS()
	defer front.Close()
	path := "/" + bucket + "/photo.txt"
	for _, origin := range []string{"http://" + local, front.URL} {
		r, err := front.Client().Get(origin + path)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != 403 {
			t.Fatalf("anonymous status %d", r.StatusCode)
		}
	}
	curl := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("curl", append([]string{"-ksS", "--noproxy", "*", "--aws-sigv4", "aws:amz:us-east-1:s3", "-w", "%{http_code}"}, args...)...)
		result, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v %s", err, result)
		}
		return string(result)
	}
	url := front.URL + path
	signed := func(args ...string) string {
		return curl(append([]string{"-u", "testuser:test-secret", url}, args...)...)
	}
	if got := curl("-u", "testuser:test-secret", url+"?uploads=", "-X", "POST", "-H", "Content-Length: 0"); !strings.Contains(got, "<InitiateMultipartUploadResult>") {
		t.Fatal(got)
	}
	if got := signed("-X", "PUT", "--data-binary", "hello"); !strings.HasSuffix(got, "200") {
		t.Fatal(got)
	}
	if b, err := os.ReadFile(filepath.Join(dir, bucket, "photo.txt")); err != nil || !bytes.Equal(b, []byte("hello")) {
		t.Fatal("missing content on disk", err)
	}
	if got := signed("-r", "1-3"); got != "ell206" {
		t.Fatal(got)
	}
	if got := curl("-u", "testuser:wrong", url); !strings.HasSuffix(got, "403") {
		t.Fatal(got)
	}
	if got := signed("-X", "DELETE"); !strings.HasSuffix(got, "204") {
		t.Fatal(got)
	}
	if got := signed(); !strings.HasSuffix(got, "404") {
		t.Fatal(got)
	}
}

func TestGatewayBoundaries(t *testing.T) {
	for _, path := range []string{"/keys", "/admin", "/stow-home/../other", "/other/item"} {
		req := httptest.NewRequest("GET", "https://home.example"+path, nil)
		req.Header.Set("Authorization", "AWS4-HMAC-SHA256 test")
		result := httptest.NewRecorder()
		gateway("127.0.0.1:1", "home.example").ServeHTTP(result, req)
		if result.Code != 403 {
			t.Fatalf("%s open", path)
		}
	}
}
