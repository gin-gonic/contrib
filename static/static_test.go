package static

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func performRequest(r http.Handler, method, path string) *httptest.ResponseRecorder {
	req, _ := http.NewRequest(method, path, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestEmptyDirectory(t *testing.T) {
	// SETUP file
	testRoot, _ := os.Getwd()
	f, err := os.CreateTemp(testRoot, "")
	if err != nil {
		t.Error(err)
	}
	defer os.Remove(f.Name())
	f.WriteString("Gin Web Framework")
	f.Close()

	dir, filename := filepath.Split(f.Name())

	router := gin.New()
	router.Use(ServeRoot("/", dir))
	router.GET("/", func(c *gin.Context) {
		c.String(200, "index")
	})
	router.GET("/a", func(c *gin.Context) {
		c.String(200, "a")
	})
	router.GET("/"+filename, func(c *gin.Context) {
		c.String(200, "this is not printed")
	})
	w := performRequest(router, "GET", "/")
	assert.Equal(t, 200, w.Code)
	assert.Equal(t, "index", w.Body.String())

	w = performRequest(router, "GET", "/"+filename)
	assert.Equal(t, 200, w.Code)
	assert.Equal(t, "Gin Web Framework", w.Body.String())

	w = performRequest(router, "GET", "/"+filename+"a")
	assert.Equal(t, 404, w.Code)

	w = performRequest(router, "GET", "/a")
	assert.Equal(t, 200, w.Code)
	assert.Equal(t, "a", w.Body.String())

	router2 := gin.New()
	router2.Use(ServeRoot("/static", dir))
	router2.GET("/"+filename, func(c *gin.Context) {
		c.String(200, "this is printed")
	})

	w = performRequest(router2, "GET", "/")
	assert.Equal(t, 404, w.Code)

	w = performRequest(router2, "GET", "/static")
	assert.Equal(t, 404, w.Code)
	router2.GET("/static", func(c *gin.Context) {
		c.String(200, "index")
	})

	w = performRequest(router2, "GET", "/static")
	assert.Equal(t, 200, w.Code)

	w = performRequest(router2, "GET", "/"+filename)
	assert.Equal(t, 200, w.Code)
	assert.Equal(t, "this is printed", w.Body.String())

	w = performRequest(router2, "GET", "/static/"+filename)
	assert.Equal(t, 200, w.Code)
	assert.Equal(t, "Gin Web Framework", w.Body.String())
}
