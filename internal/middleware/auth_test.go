package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/pkg/auth"
	"go-gin-boilerplate/pkg/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type fakeAuthRepository struct {
	user              *model.User
	err               error
	permissionAllowed bool
	permissionErr     error
	gotPermissionUser uint64
	gotMethod         string
	gotPath           string
	apiPermissions    []model.UserAPIPermission
	listErr           error
	listCalls         int
	hasCalls          int
}

type fakeSystemInfoRepository struct {
	info *model.SystemInfo
	err  error
}

type fakeTokenBlacklistRepository struct {
	revoked  bool
	err      error
	gotToken string
}

func (r *fakeTokenBlacklistRepository) Revoke(context.Context, string, time.Time) error {
	return errors.New("not implemented")
}

func (r *fakeTokenBlacklistRepository) IsRevoked(_ context.Context, token string) (bool, error) {
	r.gotToken = token
	return r.revoked, r.err
}

func (r *fakeSystemInfoRepository) Get(context.Context) (*model.SystemInfo, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.info, nil
}

func (r *fakeSystemInfoRepository) Update(
	context.Context,
	model.SystemInfoUpdate,
) (*model.SystemInfo, error) {
	return nil, errors.New("not implemented")
}

func (r *fakeAuthRepository) GetByID(id uint64) (*model.User, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.user, nil
}

func (r *fakeAuthRepository) GetByPhone(phone string) (*model.User, error) {
	return nil, errors.New("not implemented")
}

func (r *fakeAuthRepository) GetPermissionsByUserID(userID uint64) ([]model.UserPermission, error) {
	return nil, errors.New("not implemented")
}

func (r *fakeAuthRepository) HasAPIPermission(_ context.Context, userID uint64, method, path string) (bool, error) {
	r.hasCalls++
	r.gotPermissionUser = userID
	r.gotMethod = method
	r.gotPath = path
	return r.permissionAllowed, r.permissionErr
}

func (r *fakeAuthRepository) ListUserAPIPermissions(context.Context) ([]model.UserAPIPermission, error) {
	r.listCalls++
	if r.listErr != nil {
		return nil, r.listErr
	}
	return r.apiPermissions, nil
}

func TestAuthAllowsValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth.SetSecret("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { auth.SetSecret("") })

	token, expiresAt, err := auth.GenerateToken(12, 3, time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	router := gin.New()
	router.Use(Auth(
		&fakeAuthRepository{user: &model.User{ID: 12, Status: 1}},
		&fakeSystemInfoRepository{info: &model.SystemInfo{ID: 1, TokenVersion: 3}},
		&fakeTokenBlacklistRepository{},
	))
	router.GET("/protected", func(c *gin.Context) {
		userID, ok := GetAuthUserID(c)
		if !ok {
			t.Fatal("auth user id missing")
		}
		tokenExp, ok := GetAuthTokenExp(c)
		if !ok {
			t.Fatal("auth token exp missing")
		}
		authToken, ok := GetAuthToken(c)
		if !ok || authToken != token {
			t.Fatalf("auth token = %q, want request token", authToken)
		}
		c.JSON(http.StatusOK, gin.H{"user_id": userID, "token_exp": tokenExp})
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body=%s", w.Code, w.Body.String())
	}
	var body struct {
		UserID   uint64 `json:"user_id"`
		TokenExp int64  `json:"token_exp"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.UserID != 12 || body.TokenExp != expiresAt.Unix() {
		t.Fatalf("body = %+v, want authenticated context values", body)
	}
}

func TestAuthRejectsMissingBearerToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(Auth(
		&fakeAuthRepository{user: &model.User{ID: 12, Status: 1}},
		&fakeSystemInfoRepository{info: &model.SystemInfo{ID: 1, TokenVersion: 3}},
		&fakeTokenBlacklistRepository{},
	))
	router.GET("/protected", func(c *gin.Context) {
		t.Fatal("handler should not be called")
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/protected", nil))

	assertResponse(t, w, http.StatusUnauthorized, http.StatusUnauthorized, "缺少或无效的 Authorization Bearer Token")
}

func TestAuthChecksTokenBlacklistBeforeRepositories(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth.SetSecret("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { auth.SetSecret("") })

	token, _, err := auth.GenerateToken(12, 3, time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}
	tokenBlacklistRepo := &fakeTokenBlacklistRepository{revoked: true}

	router := gin.New()
	router.Use(Auth(
		&fakeAuthRepository{err: errors.New("user repository should not be called")},
		&fakeSystemInfoRepository{err: errors.New("system info repository should not be called")},
		tokenBlacklistRepo,
	))
	router.GET("/protected", func(c *gin.Context) {
		t.Fatal("handler should not be called")
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assertResponse(t, w, http.StatusUnauthorized, http.StatusUnauthorized, "登录已退出")
	if tokenBlacklistRepo.gotToken != token {
		t.Fatalf("blacklist token = %q, want request token", tokenBlacklistRepo.gotToken)
	}
}

func TestAuthRejectsRequestWhenTokenBlacklistIsUnavailable(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth.SetSecret("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { auth.SetSecret("") })

	token, _, err := auth.GenerateToken(12, 3, time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	router := gin.New()
	router.Use(Auth(
		&fakeAuthRepository{user: &model.User{ID: 12, Status: 1}},
		&fakeSystemInfoRepository{info: &model.SystemInfo{ID: 1, TokenVersion: 3}},
		&fakeTokenBlacklistRepository{err: errors.New("redis unavailable")},
	))
	router.GET("/protected", func(c *gin.Context) {
		t.Fatal("handler should not be called")
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assertResponse(t, w, http.StatusInternalServerError, http.StatusInternalServerError, "redis unavailable")
}

func TestAuthRejectsInactiveUserOrStaleToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth.SetSecret("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { auth.SetSecret("") })

	tests := []struct {
		name         string
		user         *model.User
		tokenVersion uint64
	}{
		{name: "inactive user", user: &model.User{ID: 12, Status: 0}, tokenVersion: 3},
		{name: "stale token", user: &model.User{ID: 12, Status: 1}, tokenVersion: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, _, err := auth.GenerateToken(12, 3, time.Hour)
			if err != nil {
				t.Fatalf("GenerateToken() error = %v", err)
			}

			router := gin.New()
			router.Use(Auth(
				&fakeAuthRepository{user: tt.user},
				&fakeSystemInfoRepository{info: &model.SystemInfo{ID: 1, TokenVersion: tt.tokenVersion}},
				&fakeTokenBlacklistRepository{},
			))
			router.GET("/protected", func(c *gin.Context) {
				t.Fatal("handler should not be called")
			})

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assertResponse(t, w, http.StatusUnauthorized, http.StatusUnauthorized, "登录已过期或无效")
		})
	}
}

func TestAuthMapsRepositoryErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth.SetSecret("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { auth.SetSecret("") })

	tests := []struct {
		name       string
		repoErr    error
		wantStatus int
		wantCode   int
	}{
		{name: "missing user", repoErr: gorm.ErrRecordNotFound, wantStatus: http.StatusUnauthorized, wantCode: http.StatusUnauthorized},
		{name: "repository failure", repoErr: errors.New("database down"), wantStatus: http.StatusInternalServerError, wantCode: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, _, err := auth.GenerateToken(12, 3, time.Hour)
			if err != nil {
				t.Fatalf("GenerateToken() error = %v", err)
			}

			router := gin.New()
			router.Use(Auth(
				&fakeAuthRepository{err: tt.repoErr},
				&fakeSystemInfoRepository{info: &model.SystemInfo{ID: 1, TokenVersion: 3}},
				&fakeTokenBlacklistRepository{},
			))
			router.GET("/protected", func(c *gin.Context) {
				t.Fatal("handler should not be called")
			})

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			var body response.Response
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if w.Code != tt.wantStatus || body.Code != tt.wantCode {
				t.Fatalf("status/code = %d/%d, want %d/%d; body=%s", w.Code, body.Code, tt.wantStatus, tt.wantCode, w.Body.String())
			}
		})
	}
}

func TestAuthMapsSystemInfoRepositoryError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	auth.SetSecret("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { auth.SetSecret("") })

	token, _, err := auth.GenerateToken(12, 3, time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken() error = %v", err)
	}

	router := gin.New()
	router.Use(Auth(
		&fakeAuthRepository{user: &model.User{ID: 12, Status: 1}},
		&fakeSystemInfoRepository{err: errors.New("system info unavailable")},
		&fakeTokenBlacklistRepository{},
	))
	router.GET("/protected", func(c *gin.Context) {
		t.Fatal("handler should not be called")
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assertResponse(t, w, http.StatusInternalServerError, http.StatusInternalServerError, "system info unavailable")
}

func assertResponse(t *testing.T, w *httptest.ResponseRecorder, wantStatus, wantCode int, wantMsg string) {
	t.Helper()

	var body response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if w.Code != wantStatus || body.Code != wantCode || body.Msg != wantMsg {
		t.Fatalf("response = status %d body %+v, want status %d code %d msg %q", w.Code, body, wantStatus, wantCode, wantMsg)
	}
}
