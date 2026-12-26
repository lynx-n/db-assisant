//go:build integration

package service_api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"DBAssistant/pkg/middlerware/authz"
	"DBAssistant/pkg/middlerware/db"
	"DBAssistant/pkg/utils"

	"github.com/gin-gonic/gin"
)

func TestProvisionRoutes(t *testing.T) {
	cfg, err := utils.LoadConfig("../../cmd/instance-service/config-dev.yml")
	if err != nil {
		t.Skipf("load config: %v", err)
	}
	if err := db.InitDBFromConfig(db.ConfigFromDB(cfg.DBConfig)); err != nil {
		t.Skipf("connect mysql: %v", err)
	}
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("authzIdentity", &authz.Identity{IsPlatformAdmin: true})
		c.Set("authzProjectID", int64(0))
		c.Next()
	})
	InitInstanceRouter(r)

	t.Run("options", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/tenant/api/v1/instance/provision/options", nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		var body struct {
			Code int `json:"code"`
			Data struct {
				Providers []struct {
					Provider string `json:"provider"`
					Specs    []any  `json:"specs"`
				} `json:"providers"`
			} `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Code != http.StatusOK || len(body.Data.Providers) == 0 {
			t.Fatalf("unexpected body: %s", w.Body.String())
		}
		if body.Data.Providers[0].Provider != "tencentcloud" || len(body.Data.Providers[0].Specs) < 6 {
			t.Fatalf("unexpected providers: %s", w.Body.String())
		}
	})

	t.Run("tasks", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/tenant/api/v1/instance/provision/tasks?status=all&limit=5", nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
		var body struct {
			Code int   `json:"code"`
			Data []any `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if body.Code != http.StatusOK {
			t.Fatalf("unexpected body: %s", w.Body.String())
		}
	})

	t.Run("task not found", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/tenant/api/v1/instance/provision/not-exist", nil)
		r.ServeHTTP(w, req)
		if w.Code != http.StatusNotFound {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	})

	t.Run("bad request", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/tenant/api/v1/instance/provision", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		r.ServeHTTP(w, req)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
		}
	})
}
