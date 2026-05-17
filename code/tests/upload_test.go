package tests

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func multipartRequestBody(t *testing.T, fieldName string, files map[string]string) (*bytes.Buffer, string) {
	t.Helper()
	body := bytes.NewBuffer(nil)
	writer := multipart.NewWriter(body)
	for filename, content := range files {
		part, err := writer.CreateFormFile(fieldName, filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(part, content); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return body, writer.FormDataContentType()
}

func TestUploadRequiresFile(t *testing.T) {
	handler := newTestServer(t)
	body := bytes.NewBuffer(nil)
	writer := multipart.NewWriter(body)
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	recorder := performRequest(handler, http.MethodPost, "/upload", body, map[string]string{
		"content-type": writer.FormDataContentType(),
	})
	data := decodeJSON(t, recorder)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", recorder.Code)
	}
	errors := data["data"].(map[string]any)["errors"].(map[string]any)
	if errors["files"].([]any)[0] != "请选择要上传的文件" {
		t.Fatalf("errors = %#v", errors)
	}
}

func TestUploadSingleFile(t *testing.T) {
	handler := newTestServer(t)
	root := testRoot(t)
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Join(root, "storage")) })
	body, contentType := multipartRequestBody(t, "file", map[string]string{"demo.png": "image-data"})

	recorder := performRequest(handler, http.MethodPost, "/upload", body, map[string]string{
		"content-type": contentType,
	})
	data := decodeJSON(t, recorder)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	respData := data["data"].(map[string]any)
	files := respData["files"].([]any)
	first := files[0].(map[string]any)
	if respData["count"].(float64) != 1 || first["success"] != true {
		t.Fatalf("unexpected upload response: %#v", respData)
	}
	if first["path"] == "" || first["abs_path"] == "" || first["ext"] != "png" {
		t.Fatalf("unexpected file result: %#v", first)
	}
}

func TestUploadMultiFiles(t *testing.T) {
	handler := newTestServer(t)
	root := testRoot(t)
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Join(root, "storage")) })
	body, contentType := multipartRequestBody(t, "files", map[string]string{
		"a.png": "a",
		"b.jpg": "b",
	})

	recorder := performRequest(handler, http.MethodPost, "/upload", body, map[string]string{
		"content-type": contentType,
	})
	data := decodeJSON(t, recorder)
	respData := data["data"].(map[string]any)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if respData["count"].(float64) != 2 {
		t.Fatalf("count = %#v", respData["count"])
	}
}

func TestUploadRejectsUnsupportedExtension(t *testing.T) {
	handler := newTestServer(t)
	body, contentType := multipartRequestBody(t, "file", map[string]string{"bad.exe": "data"})

	recorder := performRequest(handler, http.MethodPost, "/upload", body, map[string]string{
		"content-type": contentType,
	})
	data := decodeJSON(t, recorder)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", recorder.Code)
	}
	errors := data["data"].(map[string]any)["errors"].(map[string]any)
	if errors["bad.exe"] == nil {
		t.Fatalf("expected bad.exe error, got %#v", errors)
	}
}

func TestUploadPatternCannotEscapeStorage(t *testing.T) {
	t.Setenv("FILE_UPLOAD_PATTERN", "../outside/[name].[ext]")
	handler := newTestServer(t)
	root := testRoot(t)
	t.Cleanup(func() { _ = os.RemoveAll(filepath.Join(root, "storage")) })
	body, contentType := multipartRequestBody(t, "file", map[string]string{"../safe.png": "data"})

	recorder := performRequest(handler, http.MethodPost, "/upload", body, map[string]string{
		"content-type": contentType,
	})
	data := decodeJSON(t, recorder)
	respData := data["data"].(map[string]any)
	file := respData["files"].([]any)[0].(map[string]any)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", recorder.Code, recorder.Body.String())
	}
	if file["path"] != "storage/outside/safe.png" {
		t.Fatalf("path = %#v", file["path"])
	}
}

func testRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(wd)
}
