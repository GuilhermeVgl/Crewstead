package objectstore

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestS3OperationsAgainstHTTPProvider(t *testing.T) {
	var gotRange string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.Method == http.MethodHead && r.URL.Path == "/bucket":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPut && q.Has("cors"):
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && q.Has("uploads"):
			w.Header().Set("Content-Type", "application/xml")
			_, _ = fmt.Fprint(w, "<InitiateMultipartUploadResult><UploadId>upload-1</UploadId></InitiateMultipartUploadResult>")
		case r.Method == http.MethodPost && q.Has("uploadId"):
			w.Header().Set("Content-Type", "application/xml")
			_, _ = fmt.Fprint(w, "<CompleteMultipartUploadResult></CompleteMultipartUploadResult>")
		case r.Method == http.MethodHead:
			w.Header().Set("Content-Length", "6")
		case r.Method == http.MethodGet:
			gotRange = r.Header.Get("Range")
			_, _ = fmt.Fprint(w, "bcdef")
		case r.Method == http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected provider request: %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	defer server.Close()
	store, err := NewS3(S3Config{Endpoint: server.URL, PublicEndpoint: "https://public.example.test", Bucket: "bucket", AccessKeyID: "test", SecretAccessKey: "synthetic", PathStyle: true})
	if err != nil {
		t.Fatal(err)
	}
	s := store.(*s3Store)
	ctx := context.Background()
	if err := s.EnsureBucket(ctx); err != nil {
		t.Fatal(err)
	}
	upload, err := s.CreateMultipart(ctx, "file")
	if err != nil || upload != "upload-1" {
		t.Fatalf("create: %q, %v", upload, err)
	}
	signed, err := s.PresignPart(ctx, "file", upload, 1, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(signed)
	if err != nil || parsed.Host != "public.example.test" || parsed.Query().Get("uploadId") != upload {
		t.Fatalf("presigned part: %s, %v", signed, err)
	}
	if err := s.Complete(ctx, "file", upload, []Part{{Number: 1, ETag: "etag"}}); err != nil {
		t.Fatal(err)
	}
	if err := s.Abort(ctx, "file", upload); err != nil {
		t.Fatal(err)
	}
	size, err := s.Size(ctx, "file")
	if err != nil || size != 6 {
		t.Fatalf("size: %d, %v", size, err)
	}
	data, err := s.ReadRange(ctx, "file", 1, 3)
	if err != nil || string(data) != "bcd" || gotRange != "bytes=1-3" {
		t.Fatalf("range: %q %s %v", data, gotRange, err)
	}
	signed, err = s.PresignGet(ctx, "file", time.Minute)
	if err != nil || !strings.HasPrefix(signed, "https://public.example.test/") {
		t.Fatalf("presigned get: %s, %v", signed, err)
	}
	if err := s.Delete(ctx, "file"); err != nil {
		t.Fatal(err)
	}
}

func TestS3MapsMissingObjectsAndReportsProviderErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		if r.URL.Query().Has("uploadId") {
			w.WriteHeader(http.StatusNotFound)
			_, _ = fmt.Fprint(w, "<Error><Code>NoSuchUpload</Code><Message>missing</Message></Error>")
			return
		}
		w.WriteHeader(http.StatusForbidden)
		_, _ = fmt.Fprint(w, "<Error><Code>AccessDenied</Code><Message>denied</Message></Error>")
	}))
	defer server.Close()
	store, err := NewS3(S3Config{Endpoint: server.URL, Bucket: "bucket", AccessKeyID: "test", SecretAccessKey: "synthetic", PathStyle: true})
	if err != nil {
		t.Fatal(err)
	}
	s := store.(*s3Store)
	ctx := context.Background()
	if err := s.Abort(ctx, "file", "gone"); err != nil {
		t.Fatalf("missing upload abort: %v", err)
	}
	if err := s.Complete(ctx, "file", "gone", nil); !errors.Is(err, ErrNotFound) {
		t.Fatalf("complete missing upload: %v", err)
	}
	if err := s.Delete(ctx, "file"); err == nil {
		t.Fatal("expected provider error")
	}
	if _, err := s.Size(ctx, "file"); err == nil {
		t.Fatal("expected provider error")
	}
	if _, err := s.ReadRange(ctx, "file", 0, 1); err == nil {
		t.Fatal("expected provider error")
	}
}
