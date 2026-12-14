package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestFixedWindowLimiterResetsAfterWindow(t *testing.T) {
	limiter := newFixedWindowLimiter(2, time.Minute)
	now := time.Now()

	if allowed, _ := limiter.allow("player|127.0.0.1", now); !allowed {
		t.Fatal("first request should be allowed")
	}
	if allowed, _ := limiter.allow("player|127.0.0.1", now.Add(time.Second)); !allowed {
		t.Fatal("second request should be allowed")
	}
	if allowed, retry := limiter.allow("player|127.0.0.1", now.Add(2*time.Second)); allowed || retry <= 0 {
		t.Fatal("third request should be limited with a retry delay")
	}
	if allowed, _ := limiter.allow("player|127.0.0.1", now.Add(time.Minute)); !allowed {
		t.Fatal("request after the window should be allowed")
	}
}

func TestRateLimitMiddlewareReturns429(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/limited", NewRateLimitMiddleware(1, time.Minute), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	for requestNumber := 0; requestNumber < 2; requestNumber++ {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/limited", nil)
		router.ServeHTTP(recorder, request)
		if requestNumber == 0 && recorder.Code != http.StatusNoContent {
			t.Fatalf("first request status = %d, want %d", recorder.Code, http.StatusNoContent)
		}
		if requestNumber == 1 && (recorder.Code != http.StatusTooManyRequests || recorder.Header().Get("Retry-After") == "") {
			t.Fatalf("limited request status/header = %d/%q, want 429 and Retry-After", recorder.Code, recorder.Header().Get("Retry-After"))
		}
	}
}
