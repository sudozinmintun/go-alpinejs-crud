package controller

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"todo/config"
	"todo/models"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestEnv() *gin.Engine {
	// Connect to temporary in-memory SQLite DB
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to test database")
	}

	// Set global DB
	config.DB = db

	// Migrate model
	db.AutoMigrate(&models.Post{})

	// Seed one example post
	db.Create(&models.Post{Title: "Test Post", Content: "This is a test post"})

	// Setup Gin router
	r := gin.Default()
	r.GET("/posts", GetPosts)
	r.POST("/posts", CreatePost)
	return r
}

func TestGetPosts(t *testing.T) {
	router := setupTestEnv()

	req, _ := http.NewRequest("GET", "/posts", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "Test Post")
}

func TestCreatePost(t *testing.T) {
	router := setupTestEnv()

	body := `{"title": "New Post", "content": "Hello from test"}`
	req, _ := http.NewRequest("POST", "/posts", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "New Post")
}
