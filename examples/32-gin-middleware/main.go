package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gin-gonic/gin"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrOverQuota = errors.New("token quota used up")
)

func trace(c *gin.Context) {
	fmt.Println("  before", c.Request.URL.Path)
	c.Next() // run everything after this one, then come back
	fmt.Println("  after", c.Writer.Status())
}

func auth(keys map[string]string) gin.HandlerFunc { // configured middleware: a closure
	return func(c *gin.Context) {
		tenant, ok := keys[strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")]
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "bad key"})
			return
		}
		c.Set("tenant", tenant)
	}
}

// One place turns domain errors into status codes.
func errorMapper(c *gin.Context) {
	c.Next()
	if len(c.Errors) == 0 {
		return
	}
	err := c.Errors.Last().Err
	switch {
	case errors.Is(err, ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrOverQuota):
		c.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
	default: // do not leak internals
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal error"})
	}
}

func getDoc(c *gin.Context) {
	switch id := c.Param("id"); id {
	case "1":
		c.JSON(http.StatusOK, gin.H{"id": id, "tenant": c.GetString("tenant")})
	case "2":
		_ = c.Error(fmt.Errorf("doc %s: %w", id, ErrOverQuota)) // record it, let the mapper answer
	default:
		_ = c.Error(fmt.Errorf("doc %s: %w", id, ErrNotFound))
	}
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery(), trace, auth(map[string]string{"k1": "acme"}), errorMapper)
	r.GET("/docs/:id", getDoc)

	for _, t := range [][2]string{{"1", "k1"}, {"2", "k1"}, {"9", "k1"}, {"1", "wrong"}} {
		req := httptest.NewRequest("GET", "/docs/"+t[0], nil)
		req.Header.Set("Authorization", "Bearer "+t[1])
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		fmt.Println(rec.Code, rec.Body)
	}
}
