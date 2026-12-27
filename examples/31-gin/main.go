package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gin-gonic/gin"
)

type AskRequest struct {
	Question string  `json:"question" binding:"required,max=2000"`
	TopK     int     `json:"top_k" binding:"omitempty,min=1,max=20"`
	Temp     float64 `json:"temperature" binding:"gte=0,lte=2"`
}

type Server struct{ model string } // dependencies are fields, not globals

func (s *Server) ask(c *gin.Context) {
	req := AskRequest{TopK: 5} // defaults go in before binding
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
		return // c.JSON does not stop the handler
	}
	c.JSON(http.StatusOK, gin.H{
		"collection": c.Param("name"),
		"answer":     fmt.Sprintf("%s says: %s (top %d)", s.model, req.Question, req.TopK),
	})
}

func (s *Server) Routes() http.Handler {
	r := gin.New()
	r.GET("/healthz", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	v1 := r.Group("/v1") // like an APIRouter with a prefix
	v1.POST("/collections/:name/ask", s.ask)
	return r
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	h := (&Server{model: "fake-1"}).Routes()

	for _, body := range []string{
		`{"question":"what is a slice?"}`,
		`{"question":"hi","top_k":99}`,
		`{}`,
	} {
		rec := httptest.NewRecorder() // tests a handler with no network
		h.ServeHTTP(rec, httptest.NewRequest("POST", "/v1/collections/go/ask", strings.NewReader(body)))
		fmt.Println(rec.Code, rec.Body)
	}
}
