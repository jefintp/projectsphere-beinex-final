package openapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gopkg.in/yaml.v3"
)

func TestOpenAPISpecIsServed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	Register(router)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "application/yaml") {
		t.Fatalf("Content-Type = %q, want application/yaml", contentType)
	}
	for _, expected := range []string{
		"openapi: 3.0.3",
		"/api/v1/auth/register:",
		"/api/v1/organization/users:",
		"/api/v1/projects:",
		"/api/v1/tasks:",
		"/api/v1/notifications:",
		"/health:",
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("served OpenAPI document does not contain %q", expected)
		}
	}
}

func TestOpenAPISpecIsValidYAMLAndDeclaresImplementedRoutes(t *testing.T) {
	var document struct {
		OpenAPI string         `yaml:"openapi"`
		Paths   map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(spec, &document); err != nil {
		t.Fatalf("parse embedded OpenAPI YAML: %v", err)
	}
	if document.OpenAPI != "3.0.3" {
		t.Fatalf("OpenAPI version = %q, want 3.0.3", document.OpenAPI)
	}
	expected := map[string][]string{
		"/health":                                           {"get"},
		"/openapi.yaml":                                     {"get"},
		"/api/v1/auth/register":                             {"post"},
		"/api/v1/auth/login":                                {"post"},
		"/api/v1/auth/me":                                   {"get"},
		"/api/v1/auth/logout":                               {"post"},
		"/api/v1/auth/password":                             {"patch"},
		"/api/v1/dashboard":                                 {"get"},
		"/api/v1/organization":                              {"get", "patch"},
		"/api/v1/organization/users":                        {"get", "post"},
		"/api/v1/organization/users/{userID}":               {"patch"},
		"/api/v1/organization/users/{userID}/role":          {"patch"},
		"/api/v1/organization/users/{userID}/deactivate":    {"post"},
		"/api/v1/organization/users/{userID}/activate":      {"post"},
		"/api/v1/admin/organizations":                       {"get", "post"},
		"/api/v1/admin/organizations/{tenantID}":            {"get"},
		"/api/v1/admin/organizations/{tenantID}/status":     {"patch"},
		"/api/v1/audit-logs":                                {"get"},
		"/api/v1/admin/audit-logs":                          {"get"},
		"/api/v1/projects":                                  {"get", "post"},
		"/api/v1/projects/{projectID}":                      {"get", "put", "delete"},
		"/api/v1/projects/{projectID}/members":              {"get", "post"},
		"/api/v1/projects/{projectID}/eligible-members":     {"get"},
		"/api/v1/projects/{projectID}/members/{userID}":     {"delete"},
		"/api/v1/tasks":                                     {"get", "post"},
		"/api/v1/tasks/{taskID}":                            {"get", "put", "delete"},
		"/api/v1/tasks/{taskID}/comments":                   {"get", "post"},
		"/api/v1/tasks/{taskID}/attachments":                {"get", "post"},
		"/api/v1/tasks/{taskID}/attachments/{attachmentID}": {"get"},
		"/api/v1/tasks/{taskID}/assignee":                   {"patch"},
		"/api/v1/tasks/{taskID}/status":                     {"patch"},
		"/api/v1/notifications":                             {"get"},
		"/api/v1/notifications/read-all":                    {"patch"},
		"/api/v1/notifications/{notificationID}/read":       {"patch"},
	}
	if len(document.Paths) != len(expected) {
		t.Errorf("OpenAPI path count = %d, want %d", len(document.Paths), len(expected))
	}
	for path, methods := range expected {
		rawOperations, exists := document.Paths[path]
		if !exists {
			t.Errorf("OpenAPI document is missing implemented route %q", path)
			continue
		}
		operations, ok := rawOperations.(map[string]any)
		if !ok {
			t.Errorf("OpenAPI path %q has an invalid operation map", path)
			continue
		}
		for _, method := range methods {
			if _, exists := operations[method]; !exists {
				t.Errorf("OpenAPI document is missing %s %s", method, path)
			}
		}
		for method := range operations {
			if method == "parameters" || contains(methods, method) {
				continue
			}
			t.Errorf("OpenAPI documents unimplemented method %s %s", method, path)
		}
	}
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
