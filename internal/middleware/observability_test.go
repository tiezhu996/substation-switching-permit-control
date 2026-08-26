package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestIDRejectsUnsafeHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestID())
	router.GET("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(requestIDHeader, "trusted\nforged-log-entry")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	got := response.Header().Get(requestIDHeader)
	if got == "" || got == request.Header.Get(requestIDHeader) || !safeRequestID.MatchString(got) {
		t.Fatalf("unsafe request ID was not replaced: %q", got)
	}
}

func TestRequestIDPreservesSafeHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(RequestID())
	router.GET("/", func(c *gin.Context) { c.Status(http.StatusNoContent) })

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(requestIDHeader, "req-client-1234")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if got := response.Header().Get(requestIDHeader); got != "req-client-1234" {
		t.Fatalf("safe request ID changed: %q", got)
	}
}
