package transport

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"projectsphere/backend/internal/auth/dto"
)

func TestBindJSONRejectsClientSuppliedAuthorizationContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/", func(c *gin.Context) {
		var request dto.LoginRequest
		if err := BindJSON(c, &request); err != nil {
			WriteError(c, err)
			return
		}
		c.Status(http.StatusOK)
	})
	request := httptest.NewRequest(
		http.MethodPost,
		"/",
		strings.NewReader(`{"email":"admin@example.com","password":"secret","role":"SUPER_ADMIN","tenant_id":"00000000-0000-0000-0000-000000000001"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusBadRequest)
	}
}

func TestWriteErrorHidesDatabaseDetails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/", func(c *gin.Context) {
		WriteError(c, errors.New("database password rejected"))
	})
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
	if strings.Contains(response.Body.String(), "database password rejected") {
		t.Fatalf("response leaked internal database error: %s", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), "internal_error") {
		t.Fatalf("response did not use the generic internal error contract: %s", response.Body.String())
	}
}
