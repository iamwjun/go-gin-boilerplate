package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/internal/repository"

	"github.com/gin-gonic/gin"
)

type fakePermissionCacheRepository struct {
	snapshot    *repository.PermissionSnapshot
	found       bool
	getErr      error
	setErr      error
	getCalls    int
	setCalls    int
	setSnapshot *repository.PermissionSnapshot
}

func (r *fakePermissionCacheRepository) Get(
	context.Context,
	uint64,
) (*repository.PermissionSnapshot, bool, error) {
	r.getCalls++
	return r.snapshot, r.found, r.getErr
}

func (r *fakePermissionCacheRepository) Set(
	_ context.Context,
	snapshot *repository.PermissionSnapshot,
) error {
	r.setCalls++
	r.setSnapshot = snapshot
	if r.setErr == nil {
		r.snapshot = snapshot
		r.found = true
	}
	return r.setErr
}

func TestAuthorizeAllowsPermissionFromRedis(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userRepo := &fakeAuthRepository{}
	cacheRepo := &fakePermissionCacheRepository{
		snapshot: permissionSnapshot(9, 12, http.MethodGet, "/api/v1/users/:id"),
		found:    true,
	}

	router := authorizedTestRouter(t, userRepo, cacheRepo, http.MethodGet, "/api/v1/users/:id")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/users/42", nil))

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNoContent, w.Body.String())
	}
	if userRepo.listCalls != 0 || userRepo.hasCalls != 0 {
		t.Fatalf("mysql calls = list:%d has:%d, want none", userRepo.listCalls, userRepo.hasCalls)
	}
}

func TestAuthorizeBuildsRedisCacheOnMiss(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userRepo := &fakeAuthRepository{
		apiPermissions: []model.UserAPIPermission{
			{
				UserID:       12,
				RoleID:       2,
				PermissionID: 5,
				HTTPMethod:   http.MethodGet,
				Path:         "/api/v1/user/info",
			},
		},
	}
	cacheRepo := &fakePermissionCacheRepository{}

	router := authorizedTestRouter(t, userRepo, cacheRepo, http.MethodGet, "/api/v1/user/info")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/user/info", nil))

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNoContent, w.Body.String())
	}
	if userRepo.listCalls != 1 || cacheRepo.setCalls != 1 {
		t.Fatalf("rebuild calls = mysql:%d redis:%d, want 1/1", userRepo.listCalls, cacheRepo.setCalls)
	}
	if cacheRepo.setSnapshot == nil || cacheRepo.setSnapshot.RolePermissionVersion != 9 {
		t.Fatalf("cached snapshot = %+v, want version 9", cacheRepo.setSnapshot)
	}
}

func TestAuthorizeRebuildsRedisCacheWhenVersionChanges(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userRepo := &fakeAuthRepository{
		apiPermissions: []model.UserAPIPermission{
			{
				UserID:       12,
				RoleID:       2,
				PermissionID: 5,
				HTTPMethod:   http.MethodGet,
				Path:         "/api/v1/user/info",
			},
		},
	}
	cacheRepo := &fakePermissionCacheRepository{
		snapshot: permissionSnapshot(8, 12, http.MethodDelete, "/api/v1/user/info"),
		found:    true,
	}

	router := authorizedTestRouter(t, userRepo, cacheRepo, http.MethodGet, "/api/v1/user/info")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/user/info", nil))

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNoContent, w.Body.String())
	}
	if cacheRepo.setSnapshot == nil || cacheRepo.setSnapshot.RolePermissionVersion != 9 {
		t.Fatalf("cached snapshot = %+v, want refreshed version 9", cacheRepo.setSnapshot)
	}
}

func TestAuthorizeFallsBackToMySQLWhenRedisFails(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userRepo := &fakeAuthRepository{permissionAllowed: true}
	cacheRepo := &fakePermissionCacheRepository{getErr: errors.New("redis unavailable")}

	router := authorizedTestRouter(t, userRepo, cacheRepo, http.MethodGet, "/api/v1/user/info")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/user/info", nil))

	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusNoContent, w.Body.String())
	}
	if userRepo.hasCalls != 1 {
		t.Fatalf("mysql fallback calls = %d, want 1", userRepo.hasCalls)
	}
}

func TestAuthorizeRejectsMissingAPIPermission(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userRepo := &fakeAuthRepository{}
	cacheRepo := &fakePermissionCacheRepository{
		snapshot: repository.NewPermissionSnapshot(9, nil),
		found:    true,
	}

	router := gin.New()
	router.Use(setAuthContext(12, 9))
	router.Use(Authorize(userRepo, cacheRepo))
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
	router.Use(Authorize(&fakeAuthRepository{}, &fakePermissionCacheRepository{}))
	router.GET("/api/v1/user/info", func(c *gin.Context) {
		t.Fatal("handler should not be called")
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/user/info", nil))

	assertResponse(t, w, http.StatusUnauthorized, http.StatusUnauthorized, "登录已过期或无效")
}

func TestAuthorizeMapsMySQLFallbackError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	userRepo := &fakeAuthRepository{permissionErr: errors.New("database unavailable")}
	cacheRepo := &fakePermissionCacheRepository{getErr: errors.New("redis unavailable")}

	router := gin.New()
	router.Use(setAuthContext(12, 9))
	router.Use(Authorize(userRepo, cacheRepo))
	router.GET("/api/v1/user/info", func(c *gin.Context) {
		t.Fatal("handler should not be called")
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/user/info", nil))

	assertResponse(t, w, http.StatusInternalServerError, http.StatusInternalServerError, "database unavailable")
}

func authorizedTestRouter(
	t *testing.T,
	userRepo *fakeAuthRepository,
	cacheRepo *fakePermissionCacheRepository,
	method string,
	path string,
) *gin.Engine {
	t.Helper()

	router := gin.New()
	router.Use(setAuthContext(12, 9))
	router.Use(Authorize(userRepo, cacheRepo))
	router.Handle(method, path, func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	return router
}

func setAuthContext(userID, rolePermissionVersion uint64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(AuthUserIDKey, userID)
		c.Set(AuthRolePermissionVersionKey, rolePermissionVersion)
	}
}

func permissionSnapshot(
	version uint64,
	userID uint64,
	method string,
	path string,
) *repository.PermissionSnapshot {
	return repository.NewPermissionSnapshot(version, []model.UserAPIPermission{
		{
			UserID:       userID,
			RoleID:       2,
			PermissionID: 5,
			HTTPMethod:   method,
			Path:         path,
		},
	})
}
