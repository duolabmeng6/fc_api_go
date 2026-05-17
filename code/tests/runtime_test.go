package tests

import (
	"net/http"
	"testing"
)

func TestRuntimeDoesNotReturnSensitiveVariables(t *testing.T) {
	t.Setenv("FC_FUNCTION_NAME", "demo-func")
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_SECRET", "secret-value")
	t.Setenv("ALIBABA_CLOUD_SECURITY_TOKEN", "token-value")
	handler := newTestServer(t)

	recorder := performRequest(handler, http.MethodPost, "/get_env", nil, nil)
	data := decodeJSON(t, recorder)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
	respData := data["data"].(map[string]any)
	if respData["environment"] != "fc" {
		t.Fatalf("environment = %#v", respData["environment"])
	}
	variables := respData["variables"].(map[string]any)
	if variables["FC_FUNCTION_NAME"] != "demo-func" {
		t.Fatalf("FC_FUNCTION_NAME = %#v", variables["FC_FUNCTION_NAME"])
	}
	for key, value := range variables {
		if key == "ALIBABA_CLOUD_ACCESS_KEY_SECRET" || value == "secret-value" || value == "token-value" {
			t.Fatalf("sensitive variable leaked: %s=%v", key, value)
		}
	}
}
