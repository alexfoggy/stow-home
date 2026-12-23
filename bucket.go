package main

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httputil"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "github.com/rclone/rclone/backend/local"
	_ "github.com/rclone/rclone/cmd/serve/s3"
	"github.com/rclone/rclone/fs/rc"
)

const bucket = "stow-home"

// Call rclone in process. There is no remote-control listener or child process.
func startBucket(dir, addr, access, secret string) (string, func(), error) {
	if access == "" || secret == "" || strings.ContainsAny(access+secret, ",\r\n") {
		return "", nil, errors.New("invalid storage credentials")
	}
	for _, path := range []string{dir, filepath.Join(dir, bucket)} {
		if err := os.MkdirAll(path, 0700); err != nil {
			return "", nil, err
		}
		if st, err := os.Lstat(path); err != nil || !st.IsDir() {
			return "", nil, errors.New("use a dedicated storage directory")
		}
	}
	ctx := context.Background()
	out, err := rc.Calls.Get("serve/start").Fn(ctx, rc.Params{
		"type": "s3", "fs": dir,
		"opt": rc.Params{
			"HTTP":    rc.Params{"ListenAddr": []string{addr}, "MaxHeaderBytes": 32768},
			"AuthKey": []string{access + "," + secret}, "ForcePathStyle": true,
			"MultipartMaxUploads": 32, "MultipartStreamingBufferTotal": 128 << 20,
			"MultipartStreamingBufferLimit": 64 << 20,
		},
	})
	if err != nil {
		return "", nil, err
	}
	stop := func() { _, _ = rc.Calls.Get("serve/stop").Fn(ctx, rc.Params{"id": out["id"]}) }
	local := out["addr"].(string)
	if !strings.HasPrefix(local, "127.0.0.1:") {
		stop()
		return "", nil, errors.New("unexpected storage listener")
	}
	return local, stop, nil
}

// Only the signed S3 API can cross the tunnel. Preserve Host for SigV4.
func gateway(local, domain string) http.Handler {
	transport := &http.Transport{IdleConnTimeout: 30 * time.Second, DisableCompression: true}
	proxy := &httputil.ReverseProxy{Transport: transport, ModifyResponse: multipartResult, Rewrite: func(p *httputil.ProxyRequest) {
		p.Out.URL.Scheme = "http"
		p.Out.URL.Host = local
		p.Out.Host = p.In.Host
	}}
	slots := make(chan struct{}, 16)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		object := strings.HasPrefix(path, "/"+bucket+"/") && len(path) > len(bucket)+2
		read := r.Method == "HEAD" || r.Method == "GET"
		if r.Host != domain || !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") ||
			(!read && r.Method != "DELETE" && r.Method != "POST" && r.Method != "PUT") ||
			!(object || read && (path == "/" || path == "/"+bucket || path == "/"+bucket+"/")) ||
			strings.Contains(path, "\\") || strings.Contains(path+"/", "/../") ||
			r.Header.Get("X-Amz-Copy-Source") != "" || r.Header.Get("Upgrade") != "" {
			http.Error(w, "Access denied", http.StatusForbidden)
			return
		}
		const maxPart = 64 << 20
		if r.ContentLength > maxPart {
			http.Error(w, "Use multipart uploads", 413)
			return
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			http.Error(w, "Busy", 503)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxPart)
		proxy.ServeHTTP(w, r)
	})
}

// rclone 1.76 returns InitiateMultipartUpload without the Result suffix
// required by AWS SDKs. Only the small XML reply needs normalization.
func multipartResult(resp *http.Response) error {
	r := resp.Request
	if r.Method != "POST" || !r.URL.Query().Has("uploads") || resp.StatusCode != 200 {
		return nil
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 65537))
	if err != nil {
		return err
	}
	if len(body) > 65536 {
		return errors.New("invalid S3 response")
	}
	for _, start := range []string{"<", "</"} {
		body = bytes.Replace(body, []byte(start+"InitiateMultipartUpload>"), []byte(start+"InitiateMultipartUploadResult>"), 1)
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	resp.ContentLength = int64(len(body))
	resp.Header.Set("Content-Length", strconv.Itoa(len(body)))
	return nil
}
