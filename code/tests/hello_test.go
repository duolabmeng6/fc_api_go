package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"fc_api_go/internal/app"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Dir(wd)
	t.Setenv("APP_ENV", "test")
	t.Setenv("FC_FUNC_CODE_PATH", root)
	return app.New()
}

func decodeJSON(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var data map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &data); err != nil {
		t.Fatalf("decode response json: %v\nbody=%s", err, recorder.Body.String())
	}
	return data
}

func performRequest(handler http.Handler, method, target string, body *bytes.Buffer, headers map[string]string) *httptest.ResponseRecorder {
	if body == nil {
		body = bytes.NewBuffer(nil)
	}
	request := httptest.NewRequest(method, target, body)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestHelloQueryParams(t *testing.T) {
	handler := newTestServer(t)
	recorder := performRequest(handler, http.MethodGet, "/hello?name=张三&age=25", nil, nil)
	data := decodeJSON(t, recorder)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	if data["code"].(float64) != 200 {
		t.Fatalf("code = %v", data["code"])
	}
	body := data["data"].(map[string]any)
	if body["hello"] != "world" || body["name"] != "张三" || body["age"] != "25" {
		t.Fatalf("unexpected data: %#v", body)
	}
	if data["request_id"] == "" {
		t.Fatal("request_id missing")
	}
	if _, ok := data["duration_ms"].(float64); !ok {
		t.Fatalf("duration_ms is not number: %#v", data["duration_ms"])
	}
}

func TestHelloJSONBodyPrecedence(t *testing.T) {
	handler := newTestServer(t)
	body := bytes.NewBufferString(`{"name":"李四","age":30}`)
	recorder := performRequest(handler, http.MethodPost, "/hello?name=QueryName", body, map[string]string{
		"content-type": "application/json",
	})
	data := decodeJSON(t, recorder)
	respData := data["data"].(map[string]any)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	if respData["name"] != "李四" || respData["age"].(float64) != 30 {
		t.Fatalf("unexpected data: %#v", respData)
	}
}

func TestHelloURLEncodedForm(t *testing.T) {
	handler := newTestServer(t)
	body := bytes.NewBufferString("name=王五&age=36")
	recorder := performRequest(handler, http.MethodPost, "/hello", body, map[string]string{
		"content-type": "application/x-www-form-urlencoded",
	})
	data := decodeJSON(t, recorder)
	respData := data["data"].(map[string]any)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	if respData["name"] != "王五" || respData["age"] != "36" {
		t.Fatalf("unexpected data: %#v", respData)
	}
}

func TestHelloValidationErrors(t *testing.T) {
	handler := newTestServer(t)
	recorder := performRequest(handler, http.MethodGet, "/hello?age=abc", nil, nil)
	data := decodeJSON(t, recorder)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d", recorder.Code)
	}
	errors := data["data"].(map[string]any)["errors"].(map[string]any)
	nameErrors := errors["name"].([]any)
	ageErrors := errors["age"].([]any)
	if len(nameErrors) != 2 || nameErrors[0] != "请输入姓名" || nameErrors[1] != "姓名长度必须在 2-20 个字符之间" {
		t.Fatalf("unexpected name errors: %#v", nameErrors)
	}
	if len(ageErrors) != 2 || ageErrors[0] != "年龄必须是整数" || ageErrors[1] != "年龄必须在0-150之间" {
		t.Fatalf("unexpected age errors: %#v", ageErrors)
	}
}
