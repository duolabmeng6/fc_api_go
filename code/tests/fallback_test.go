package tests

import (
	"net/http"
	"testing"
)

func TestSystemLifecycleRoutes(t *testing.T) {
	handler := newTestServer(t)

	initialize := performRequest(handler, http.MethodPost, "/initialize", nil, nil)
	if initialize.Code != http.StatusOK || initialize.Body.String() != "" {
		t.Fatalf("unexpected /initialize response: status=%d body=%q", initialize.Code, initialize.Body.String())
	}

	preStop := performRequest(handler, http.MethodGet, "/pre-stop", nil, nil)
	if preStop.Code != http.StatusOK || preStop.Body.String() != "" {
		t.Fatalf("unexpected /pre-stop response: status=%d body=%q", preStop.Code, preStop.Body.String())
	}
}

func TestFallbackJSON(t *testing.T) {
	handler := newTestServer(t)
	recorder := performRequest(handler, http.MethodGet, "/api/not-found?name=张三", nil, nil)
	data := decodeJSON(t, recorder)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}
	if data["code"].(float64) != 404 || data["msg"] != "接口不存在" {
		t.Fatalf("unexpected response: %#v", data)
	}
	respData := data["data"].(map[string]any)
	if respData["path"] != "api/not-found" {
		t.Fatalf("path = %#v", respData["path"])
	}
	param := respData["param"].(map[string]any)
	if param["name"] != "张三" {
		t.Fatalf("param = %#v", param)
	}
}

func TestFCRequestIDPassthrough(t *testing.T) {
	handler := newTestServer(t)
	recorder := performRequest(handler, http.MethodGet, "/hello?name=赵六", nil, map[string]string{
		"x-fc-request-id": "fc-request-1",
	})
	data := decodeJSON(t, recorder)

	if recorder.Header().Get("x-fc-request-id") != "fc-request-1" {
		t.Fatalf("response header missing fc request id")
	}
	if data["fc_request_id"] != "fc-request-1" {
		t.Fatalf("body fc_request_id = %#v", data["fc_request_id"])
	}
}
