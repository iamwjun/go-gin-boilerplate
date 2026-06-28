package v1

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/internal/service"

	"github.com/gin-gonic/gin"
)

type fakeSystemInfoService struct {
	update model.SystemInfoUpdate
	info   *model.SystemInfo
	err    error
}

func (s *fakeSystemInfoService) Update(
	_ context.Context,
	update model.SystemInfoUpdate,
) (*model.SystemInfo, error) {
	s.update = update
	if s.err != nil {
		return nil, s.err
	}
	return s.info, nil
}

func TestSystemInfoHandlerUpdate(t *testing.T) {
	gin.SetMode(gin.TestMode)
	svc := &fakeSystemInfoService{
		info: &model.SystemInfo{
			ID:            1,
			SystemName:    "updated-system",
			SystemVersion: 1710000000100,
		},
	}
	router := gin.New()
	router.PATCH("/system/info", NewSystemInfoHandler(svc).Update)

	req := httptest.NewRequest(
		http.MethodPatch,
		"/system/info",
		bytes.NewBufferString(`{"system_name":"updated-system","system_version":1710000000100}`),
	)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assertAPIResponse(t, w, http.StatusOK, http.StatusOK, "success")
	if svc.update.SystemName == nil || *svc.update.SystemName != "updated-system" {
		t.Fatalf("service update = %+v, want request fields", svc.update)
	}
}

func TestSystemInfoHandlerUpdateErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name    string
		body    string
		err     error
		wantMsg string
	}{
		{name: "invalid json", body: `{`, wantMsg: "请求参数错误"},
		{name: "no fields", body: `{}`, err: service.ErrNoSystemInfoFields, wantMsg: "至少提供一个需要更新的字段"},
		{name: "empty name", body: `{"system_name":" "}`, err: service.ErrInvalidSystemName, wantMsg: "系统名称不能为空"},
		{name: "zero version", body: `{"token_version":0}`, err: service.ErrInvalidSystemInfoVersion, wantMsg: "版本号必须大于0"},
		{name: "version not increased", body: `{"token_version":1710000000100}`, err: service.ErrSystemInfoVersionNotIncreased, wantMsg: "版本号必须大于当前值"},
		{name: "repository failure", body: `{"system_name":"updated"}`, err: errors.New("redis unavailable"), wantMsg: "系统信息更新失败"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &fakeSystemInfoService{err: tt.err}
			router := gin.New()
			router.PATCH("/system/info", NewSystemInfoHandler(svc).Update)

			req := httptest.NewRequest(http.MethodPatch, "/system/info", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			var body struct {
				Code int    `json:"code"`
				Msg  string `json:"msg"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			if body.Msg != tt.wantMsg {
				t.Fatalf("response msg = %q, want %q", body.Msg, tt.wantMsg)
			}
		})
	}
}
