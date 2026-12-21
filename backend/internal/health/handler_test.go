package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

type testDatabasePinger struct {
	err error
}

func (p testDatabasePinger) Ping(context.Context) error {
	return p.err
}

func TestHealthReportsDatabaseAvailability(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name       string
		pingError  error
		wantStatus int
		wantBody   string
	}{
		{
			name:       "database available",
			wantStatus: http.StatusOK,
			wantBody:   `{"database":"ok","status":"ok"}`,
		},
		{
			name:       "database unavailable",
			pingError:  errors.New("database connection details"),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   `{"database":"unavailable","status":"unavailable"}`,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			router := gin.New()
			Register(router, testDatabasePinger{err: test.pingError})
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))

			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", response.Code, test.wantStatus)
			}
			if strings.TrimSpace(response.Body.String()) != test.wantBody {
				t.Fatalf("body = %q, want %q", response.Body.String(), test.wantBody)
			}
			if test.pingError != nil && strings.Contains(response.Body.String(), test.pingError.Error()) {
				t.Fatalf("health response exposed database failure details: %s", response.Body.String())
			}
		})
	}
}
