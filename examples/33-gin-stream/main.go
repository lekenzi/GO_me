package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// generate stands for a model that sends tokens over a channel.
func generate(ctx context.Context, stopped chan<- string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for i := range 1000 {
			select {
			case out <- fmt.Sprintf("tok%d", i):
				time.Sleep(time.Millisecond)
			case <-ctx.Done():
				stopped <- "model stopped early"
				return
			}
		}
	}()
	return out
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	stopped := make(chan string, 1)

	r := gin.New()
	r.GET("/stream", func(c *gin.Context) {
		tokens := generate(c.Request.Context(), stopped) // cancelled if the client leaves
		c.Header("Cache-Control", "no-cache")
		c.Stream(func(io.Writer) bool { // called until it returns false; flushes each time
			tok, ok := <-tokens
			if !ok {
				c.SSEvent("done", "")
				return false
			}
			c.SSEvent("token", tok)
			return true
		})
	})
	srv := httptest.NewServer(r)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/stream")
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.Header.Get("Content-Type"))
	sc, seen := bufio.NewScanner(resp.Body), 0
	for seen < 3 && sc.Scan() {
		if data, ok := strings.CutPrefix(sc.Text(), "data:"); ok {
			fmt.Println(data)
			seen++
		}
	}
	resp.Body.Close() // the user closes the tab
	fmt.Println(<-stopped)
}
