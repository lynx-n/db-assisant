package authz

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequirePlatformAdmin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code": http.StatusOK,
			"data": map[string]any{
				"isPlatformAdmin": true,
				"permissionCodes": []string{"system:job"},
			},
		})
	}))
	defer server.Close()
	t.Setenv("AUTH_SERVICE_URL", server.URL)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/admin", RequirePlatformAdmin(NewClient()), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	request.Header.Set("Access_token", "token")
	request.Header.Set("Refresh_token", "refresh")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("unexpected status: %d body=%s", recorder.Code, recorder.Body.String())
	}
}

func TestRequirePlatformAdminRejectsTenant(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code": http.StatusOK,
			"data": map[string]any{
				"isPlatformAdmin": false,
				"permissionCodes": []string{"instance:read"},
			},
		})
	}))
	defer server.Close()
	t.Setenv("AUTH_SERVICE_URL", server.URL)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/admin", RequirePlatformAdmin(NewClient()), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	request := httptest.NewRequest(http.MethodGet, "/admin", nil)
	request.Header.Set("Access_token", "token")
	request.Header.Set("Refresh_token", "refresh")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("unexpected status: %d body=%s", recorder.Code, recorder.Body.String())
	}
}
