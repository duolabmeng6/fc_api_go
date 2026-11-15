package core

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestResponseLoggingRespectsDisabledStreaming(t *testing.T) {
	core, logs := observer.New(zap.InfoLevel)
	loggerMu.Lock()
	previous := loggers["app"]
	loggers["app"] = &StructuredLogger{name: "app", logger: zap.New(core)}
	loggerMu.Unlock()
	t.Cleanup(func() {
		loggerMu.Lock()
		defer loggerMu.Unlock()
		if previous == nil {
			delete(loggers, "app")
		} else {
			loggers["app"] = previous
		}
	})

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestLifecycleMiddleware(1024))
	payload := bytes.Repeat([]byte("x"), 4*1024*1024)
	var captured int
	router.GET("/stream", func(c *gin.Context) {
		c.Set(ContextLogResponse, false)
		c.Status(http.StatusPartialContent)
		_, _ = c.Writer.Write(payload)
		c.Writer.Flush()
		captured = c.Writer.(*bodyLogWriter).body.Len()
	})
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/stream", nil))
	if recorder.Code != http.StatusPartialContent || !recorder.Flushed || !bytes.Equal(recorder.Body.Bytes(), payload) {
		t.Fatal("stream response content or status changed")
	}
	if captured != 0 {
		t.Fatalf("disabled response logging retained %d bytes", captured)
	}
	entries := logs.FilterMessage("Response sent").All()
	if len(entries) != 1 {
		t.Fatalf("got %d response logs", len(entries))
	}
	fields := entries[0].ContextMap()
	if _, ok := fields["response_body"]; ok {
		t.Fatal("disabled response body appeared in log")
	}
}

func TestResponseLoggingCapsAndMarksTruncation(t *testing.T) {
	t.Setenv("LOG_BODY_MAX_BYTES", "")
	const maxResponseLogBodyBytes = 64 * 1024
	core, logs := observer.New(zap.InfoLevel)
	loggerMu.Lock()
	previous := loggers["app"]
	loggers["app"] = &StructuredLogger{name: "app", logger: zap.New(core)}
	loggerMu.Unlock()
	t.Cleanup(func() {
		loggerMu.Lock()
		defer loggerMu.Unlock()
		if previous == nil {
			delete(loggers, "app")
		} else {
			loggers["app"] = previous
		}
	})

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestLifecycleMiddleware(1024))
	payload := strings.Repeat("A", maxResponseLogBodyBytes+100)
	var captured int
	router.GET("/large", func(c *gin.Context) {
		_, _ = c.Writer.WriteString(payload[:13])
		_, _ = c.Writer.Write([]byte(payload[13:]))
		captured = c.Writer.(*bodyLogWriter).body.Len()
	})
	router.GET("/json", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	router.GET("/large-json", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"password": "private-secret", "payload": payload}) })
	router.GET("/toggle", func(c *gin.Context) {
		_, _ = c.Writer.WriteString("first")
		c.Set(ContextLogResponse, false)
		_, _ = c.Writer.WriteString("hidden")
		c.Set(ContextLogResponse, true)
		_, _ = c.Writer.WriteString("last")
	})

	for _, path := range []string{"/large", "/json", "/toggle", "/large-json"} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if path == "/large" && (recorder.Body.String() != payload || captured != maxResponseLogBodyBytes) {
			t.Fatalf("incorrect large response or captured length: %d", captured)
		}
	}
	entries := logs.FilterMessage("Response sent").All()
	if len(entries) != 4 {
		t.Fatalf("got %d response logs", len(entries))
	}
	large := entries[0].ContextMap()
	if body, ok := large["response_body"].(string); !ok || body != payload[:maxResponseLogBodyBytes] || large["response_body_truncated"] != true {
		t.Fatalf("large body was not correctly bounded and marked: %T, %v", large["response_body"], large["response_body_truncated"])
	}
	json := entries[1].ContextMap()
	if body, ok := json["response_body"].(map[string]any); !ok || body["ok"] != true || json["response_body_truncated"] != nil {
		t.Fatalf("ordinary JSON log changed: %v", json)
	}
	toggle := entries[2].ContextMap()
	if toggle["response_body"] != "firstlast" || toggle["response_body_truncated"] != true {
		t.Fatalf("logging gap was not marked: %v", toggle)
	}
	largeJSON := entries[3].ContextMap()
	if largeJSON["response_body"] != "[truncated]" || largeJSON["response_body_truncated"] != true {
		t.Fatalf("truncated JSON must not expose undecoded sensitive values: %v", largeJSON)
	}
}

type partialResponseWriter struct{ gin.ResponseWriter }

func (w partialResponseWriter) Write(data []byte) (int, error) {
	_, _ = w.ResponseWriter.Write(data[:2])
	return 2, errors.New("interrupted")
}

func (w partialResponseWriter) WriteString(data string) (int, error) {
	_, _ = w.ResponseWriter.WriteString(data[:2])
	return 2, errors.New("interrupted")
}

func TestResponseLoggerRecordsOnlySuccessfullyWrittenBytes(t *testing.T) {
	for _, stringWrite := range []bool{false, true} {
		ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
		writer := &bodyLogWriter{ResponseWriter: partialResponseWriter{ctx.Writer}, context: ctx, body: bytes.NewBuffer(nil), limit: logBodyMaxBytes()}
		var n int
		var err error
		if stringWrite {
			n, err = writer.WriteString("abcdef")
		} else {
			n, err = writer.Write([]byte("abcdef"))
		}
		if n != 2 || err == nil || writer.body.String() != "ab" {
			t.Fatalf("unexpected partial write: %d, %v, %q", n, err, writer.body.String())
		}
	}
}

func TestResponseLoggingHonorsConfiguredLimit(t *testing.T) {
	t.Setenv("LOG_BODY_MAX_BYTES", "12")
	ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
	writer := &bodyLogWriter{ResponseWriter: ctx.Writer, context: ctx, body: bytes.NewBuffer(nil), limit: logBodyMaxBytes()}
	if _, err := writer.WriteString("1234567890123456"); err != nil {
		t.Fatal(err)
	}
	if writer.body.String() != "123456789012" || !writer.truncated {
		t.Fatalf("configured limit ignored: %q, %v", writer.body.String(), writer.truncated)
	}
}
