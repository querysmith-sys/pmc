package bodybuilder

import (
	"io"
	"mime"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBodybuilderJSONBody(t *testing.T) {
	reader, headers, err := Bodybuilder("", "", `{"name":"value"}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if headers["Content-Type"] != "application/json" {
		t.Fatalf("unexpected Content-Type: %q", headers["Content-Type"])
	}

	body, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("failed to read body: %v", err)
	}
	if string(body) != `{"name":"value"}` {
		t.Fatalf("unexpected body: %s", body)
	}
}

func TestBodybuilderCustomContentType(t *testing.T) {
	_, headers, err := Bodybuilder("", `{"Content-Type":"text/plain"}`, "hello")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if headers["Content-Type"] != "text/plain" {
		t.Fatalf("unexpected Content-Type: %q", headers["Content-Type"])
	}
}

func TestBodybuilderEmptyBody(t *testing.T) {
	reader, headers, err := Bodybuilder("", "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if reader != nil {
		t.Fatal("expected nil reader for empty body")
	}
	if len(headers) != 0 {
		t.Fatalf("expected no headers, got %v", headers)
	}
}

func TestBodybuilderInvalidHeader(t *testing.T) {
	if _, _, err := Bodybuilder("", "not-valid", ""); err == nil {
		t.Fatal("expected error for invalid header")
	}
}

func TestBodybuilderFileUpload(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(path, []byte("hello file"), 0o644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	reader, headers, err := Bodybuilder(path, "", `{"name":"value"}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mediaType, params, err := mime.ParseMediaType(headers["Content-Type"])
	if err != nil {
		t.Fatalf("invalid content type: %v", err)
	}
	if mediaType != "multipart/form-data" {
		t.Fatalf("unexpected media type: %q", mediaType)
	}

	form, err := multipart.NewReader(reader, params["boundary"]).ReadForm(1 << 20)
	if err != nil {
		t.Fatalf("failed to read form: %v", err)
	}
	defer form.RemoveAll()

	values := form.Value["name"]
	if len(values) != 1 || values[0] != "value" {
		t.Fatalf("unexpected form values: %v", form.Value)
	}

	files := form.File["file"]
	if len(files) != 1 {
		t.Fatalf("expected one uploaded file, got %d", len(files))
	}
	f, err := files[0].Open()
	if err != nil {
		t.Fatalf("failed to open uploaded file: %v", err)
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		t.Fatalf("failed to read uploaded file: %v", err)
	}
	if string(content) != "hello file" {
		t.Fatalf("unexpected file content: %q", content)
	}
}

func TestBodybuilderFileUploadInvalidBodyJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hello.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}

	if _, _, err := Bodybuilder(path, "", "not-json"); err == nil || !strings.Contains(err.Error(), "invalid body JSON") {
		t.Fatalf("expected invalid body JSON error, got: %v", err)
	}
}
