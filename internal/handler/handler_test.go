package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"shorty/internal/cache"

	"github.com/gin-gonic/gin"
)

type fakeStorage struct {
	saveFn func(code, url string) error
	getFn  func(code string) (string, error)
}

func (s *fakeStorage) Save(code, url string) error {
	if s.saveFn != nil {
		return s.saveFn(code, url)
	}
	return nil
}

func (s *fakeStorage) Get(code string) (string, error) {
	if s.getFn != nil {
		return s.getFn(code)
	}
	return "", sql.ErrNoRows
}

func setupRouter(h *Handler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/shorten", h.Shorten)
	r.GET("/:code", h.Redirect)
	return r
}

func TestShorten_ReturnsShortURL(t *testing.T) {
	st := &fakeStorage{}
	c := cache.NewMemoryCache(10, time.Hour)
	h := New(c, st)
	r := setupRouter(h)

	req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(`{"url":"https://example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp struct {
		ShortURL string `json:"short_url"`
		Code     string `json:"code"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp.Code == "" || resp.ShortURL == "" {
		t.Fatalf("expected short url and code in response, got %+v", resp)
	}
}

func TestShorten_InvalidRequest(t *testing.T) {
	st := &fakeStorage{}
	c := cache.NewMemoryCache(10, time.Hour)
	h := New(c, st)
	r := setupRouter(h)

	req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(`{"url":"not-a-url"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", w.Code)
	}
}

func TestRedirect_FromStore(t *testing.T) {
	st := &fakeStorage{
		getFn: func(code string) (string, error) {
			if code == "abc123" {
				return "https://example.com", nil
			}
			return "", sql.ErrNoRows
		},
	}
	c := cache.NewMemoryCache(10, time.Hour)
	h := New(c, st)
	r := setupRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/abc123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusFound {
		t.Fatalf("expected status 302, got %d", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "https://example.com" {
		t.Fatalf("expected redirect to https://example.com, got %s", loc)
	}
}

func TestRedirect_NotFound(t *testing.T) {
	st := &fakeStorage{
		getFn: func(code string) (string, error) {
			return "", sql.ErrNoRows
		},
	}
	c := cache.NewMemoryCache(10, time.Hour)
	h := New(c, st)
	r := setupRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", w.Code)
	}
}

func TestRedirect_InternalError(t *testing.T) {
	st := &fakeStorage{
		getFn: func(code string) (string, error) {
			return "", errors.New("db is down")
		},
	}
	c := cache.NewMemoryCache(10, time.Hour)
	h := New(c, st)
	r := setupRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/abc123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", w.Code)
	}
}
