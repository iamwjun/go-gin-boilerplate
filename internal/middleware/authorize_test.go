package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAuthorizeAllowsMatchingAPIPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userRepo := &fakeAuthRepository{permissionAllowed: true}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(AuthUserIDKey, uint64(12))
	})
	router.Use(Authorize(userRepo))
	router.GET("/api/v1/users/:id", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/users/42", nil))

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNoContent, w.Body.String())
	}
	if userRepo.gotPermissionUser != 12 {
		t.Fatalf("permission user id = %d, want 12", userRepo.gotPermissionUser)
	}
	if userRepo.gotMethod != http.MethodGet || userRepo.gotPath != "/api/v1/users/:id" {
		t.Fatalf(
			"permission target = %s %s, want GET /api/v1/users/:id",
			userRepo.gotMethod,
			userRepo.gotPath,
		)
	}
}

func TestAuthorizeRejectsMissingAPIPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userRepo := &fakeAuthRepository{}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(AuthUserIDKey, uint64(12))
	})
	router.Use(Authorize(userRepo))
	router.GET("/api/v1/user/info", func(c *gin.Context) {
		t.Fatal("handler should not be called")
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/user/info", nil))

	assertResponse(t, w, http.StatusForbidden, http.StatusForbidden, "无接口访问权限")
}

func TestAuthorizeRejectsMissingAuthContext(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(Authorize(&fakeAuthRepository{permissionAllowed: true}))
	router.GET("/api/v1/user/info", func(c *gin.Context) {
		t.Fatal("handler should not be called")
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/user/info", nil))

	assertResponse(t, w, http.StatusUnauthorized, http.StatusUnauthorized, "登录已过期或无效")
}

func TestAuthorizeMapsRepositoryError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userRepo := &fakeAuthRepository{permissionErr: errors.New("database unavailable")}

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(AuthUserIDKey, uint64(12))
	})
	router.Use(Authorize(userRepo))
	router.GET("/api/v1/user/info", func(c *gin.Context) {
		t.Fatal("handler should not be called")
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/user/info", nil))

	assertResponse(t, w, http.StatusInternalServerError, http.StatusInternalServerError, "database unavailable")
}
