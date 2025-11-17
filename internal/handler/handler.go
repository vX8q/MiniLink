package handler

import (
	"database/sql"
	"net/http"
	"time"

	"shorty/internal/cache"
	"shorty/internal/shortener"

	"github.com/gin-gonic/gin"
)

type Storage interface {
	Save(code, url string) error
	Get(code string) (string, error)
}

type Handler struct {
	cache  *cache.MemoryCache
	store  Storage
	domain string
}

func New(c *cache.MemoryCache, s Storage) *Handler {
	return &Handler{
		cache:  c,
		store:  s,
		domain: "http://localhost:8080",
	}
}

type shortenReq struct {
	URL string `json:"url" binding:"required,url"`
}

type shortenResp struct {
	ShortURL string    `json:"short_url"`
	Code     string    `json:"code"`
	Expires  time.Time `json:"expires_at,omitempty"`
}

func (h *Handler) Shorten(c *gin.Context) {
	var req shortenReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request, provide JSON with valid url"})
		return
	}

	var code string
	for i := 0; i < 5; i++ {
		code = shortener.GenerateCode(6)

		if err := h.store.Save(code, req.URL); err != nil {
			continue
		}

		h.cache.Set(code, req.URL)
		resp := shortenResp{
			ShortURL: h.domain + "/" + code,
			Code:     code,
			Expires:  time.Now().Add(time.Hour),
		}
		c.JSON(http.StatusOK, resp)
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": "could not generate unique code"})
}

func (h *Handler) Redirect(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	if u, ok := h.cache.Get(code); ok {
		c.Redirect(http.StatusFound, u)
		return
	}

	u, err := h.store.Get(code)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
		return
	}

	h.cache.Set(code, u)
	c.Redirect(http.StatusFound, u)
}
