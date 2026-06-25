package v1

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-gin-boilerplate/internal/middleware"
	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/internal/service"
	"go-gin-boilerplate/pkg/response"

	"github.com/gin-gonic/gin"
)

type fakeUserService struct {
	user           *model.User
	loginResponse  *model.LoginResponse
	userInfo       *model.UserInfo
	permissions    []model.UserPermission
	errGetUser     error
	errLogin       error
	errUserInfo    error
	errPermissions error
	gotPhone       string
	gotCode        string
	gotUserID      uint64
	gotTokenExp    int64
}

func (s *fakeUserService) GetUserByID(id uint64) (*model.User, error) {
	s.gotUserID = id
	if s.errGetUser != nil {
		return nil, s.errGetUser
	}
	return s.user, nil
}

func (s *fakeUserService) LoginByPhone(phone, code string) (*model.LoginResponse, error) {
	s.gotPhone = phone
	s.gotCode = code
	if s.errLogin != nil {
		return nil, s.errLogin
	}
	return s.loginResponse, nil
}

func (s *fakeUserService) GetUserInfo(userID uint64, tokenExp int64) (*model.UserInfo, error) {
	s.gotUserID = userID
	s.gotTokenExp = tokenExp
	if s.errUserInfo != nil {
		return nil, s.errUserInfo
	}
	return s.userInfo, nil
}

func (s *fakeUserService) GetPermissions(userID uint64) ([]model.UserPermission, error) {
	s.gotUserID = userID
	if s.errPermissions != nil {
		return nil, s.errPermissions
	}
	return s.permissions, nil
}

func TestUserHandlerLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &fakeUserService{
		loginResponse: &model.LoginResponse{
			Token:     "token",
			TokenType: "Bearer",
			ExpiresAt: time.Unix(200, 0),
			User:      model.UserInfo{ID: 1, Phone: "13800138000"},
		},
	}
	router := gin.New()
	router.POST("/login", NewUserHandler(svc).Login)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"phone":"13800138000","code":"336699"}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	assertAPIResponse(t, w, http.StatusOK, 200, "success")
	if svc.gotPhone != "13800138000" || svc.gotCode != "336699" {
		t.Fatalf("service args = phone %q code %q, want request values", svc.gotPhone, svc.gotCode)
	}
}

func TestUserHandlerLoginValidationAndErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name     string
		body     string
		err      error
		wantCode int
		wantMsg  string
	}{
		{name: "invalid json", body: `{}`, wantCode: 400, wantMsg: "手机号和验证码不能为空"},
		{name: "invalid code", body: `{"phone":"13800138000","code":"000000"}`, err: service.ErrInvalidLoginCode, wantCode: 400, wantMsg: "验证码错误"},
		{name: "sms verifier disabled", body: `{"phone":"13800138000","code":"336699"}`, err: service.ErrSMSVerifierNotConfigured, wantCode: 503, wantMsg: "短信验证码服务未配置"},
		{name: "generic login error", body: `{"phone":"13800138000","code":"336699"}`, err: errors.New("user not found"), wantCode: 400, wantMsg: "user not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeUserService{errLogin: tt.err}
			router := gin.New()
			router.POST("/login", NewUserHandler(svc).Login)

			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)

			assertAPIResponse(t, w, http.StatusOK, tt.wantCode, tt.wantMsg)
		})
	}
}

func TestUserHandlerGetUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &fakeUserService{user: &model.User{ID: 3, Username: "alice"}}
	router := gin.New()
	router.GET("/users/:id", NewUserHandler(svc).GetUser)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/users/3", nil))

	assertAPIResponse(t, w, http.StatusOK, 200, "success")
	if svc.gotUserID != 3 {
		t.Fatalf("service user id = %d, want 3", svc.gotUserID)
	}
}

func TestUserHandlerGetUserRejectsInvalidID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/users/:id", NewUserHandler(&fakeUserService{}).GetUser)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/users/bad", nil))

	assertAPIResponse(t, w, http.StatusOK, 400, "参数错误")
}

func TestUserHandlerGetCurrentUser(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &fakeUserService{userInfo: &model.UserInfo{ID: 8, Username: "bob"}}
	router := gin.New()
	router.GET("/user/info", func(c *gin.Context) {
		c.Set(middleware.AuthUserIDKey, uint64(8))
		c.Set(middleware.AuthTokenExpKey, int64(200))
		NewUserHandler(svc).GetCurrentUser(c)
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/user/info", nil))

	assertAPIResponse(t, w, http.StatusOK, 200, "success")
	if svc.gotUserID != 8 || svc.gotTokenExp != 200 {
		t.Fatalf("service args = user id %d token exp %d, want auth context values", svc.gotUserID, svc.gotTokenExp)
	}
}

func TestUserHandlerGetCurrentUserRequiresAuthContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/user/info", NewUserHandler(&fakeUserService{}).GetCurrentUser)

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/user/info", nil))

	assertAPIResponse(t, w, http.StatusUnauthorized, http.StatusUnauthorized, "登录已过期或无效")
}

func TestUserHandlerGetCurrentUserPermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &fakeUserService{permissions: []model.UserPermission{{ID: 1, Code: "user:view"}}}
	router := gin.New()
	router.GET("/user/permissions", func(c *gin.Context) {
		c.Set(middleware.AuthUserIDKey, uint64(8))
		NewUserHandler(svc).GetCurrentUserPermissions(c)
	})

	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/user/permissions", nil))

	assertAPIResponse(t, w, http.StatusOK, 200, "success")
	if svc.gotUserID != 8 {
		t.Fatalf("service user id = %d, want auth context user id", svc.gotUserID)
	}
}

func assertAPIResponse(t *testing.T, w *httptest.ResponseRecorder, wantStatus, wantCode int, wantMsg string) {
	t.Helper()

	var body response.Response
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v; body=%s", err, w.Body.String())
	}
	if w.Code != wantStatus || body.Code != wantCode || body.Msg != wantMsg {
		t.Fatalf("response = status %d body %+v, want status %d code %d msg %q", w.Code, body, wantStatus, wantCode, wantMsg)
	}
}
