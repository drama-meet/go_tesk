package test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"shortlink/handler"

	"github.com/gin-gonic/gin"
)

func TestUserRegistrationValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name string
		body string
	}{
		{
			name: "无效JSON",
			body: `{"username":`,
		},
		{
			name: "缺少用户名",
			body: `{"password":"password123","email":"user@example.com"}`,
		},
		{
			name: "缺少密码",
			body: `{"username":"testuser","email":"user@example.com"}`,
		},
		{
			name: "缺少邮箱",
			body: `{"username":"testuser","password":"password123"}`,
		},
		{
			name: "用户名超过32位",
			body: `{"username":"` + strings.Repeat("a", 33) + `","password":"password123","email":"user@example.com"}`,
		},
		{
			name: "密码超过255位",
			body: `{"username":"testuser","password":"` + strings.Repeat("a", 256) + `","email":"user@example.com"}`,
		},
		{
			name: "邮箱超过255位",
			body: `{"username":"testuser","password":"password123","email":"` + strings.Repeat("a", 256) + `"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 参数校验失败时应直接返回，不应访问数据库。
			h := handler.NewUserHandler(nil, nil)
			router := gin.New()
			router.POST("/register", h.UserRH)

			req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("期望状态码 %d，实际为 %d，响应：%s", http.StatusBadRequest, recorder.Code, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), "用户名最多32位，密码最多255位") {
				t.Fatalf("响应未包含预期错误信息，实际响应：%s", recorder.Body.String())
			}
		})
	}
}

func TestUserLoginValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name string
		body string
	}{
		{
			name: "无效JSON",
			body: `{"username":`,
		},
		{
			name: "缺少用户名",
			body: `{"password":"password123"}`,
		},
		{
			name: "缺少密码",
			body: `{"username":"testuser"}`,
		},
		{
			name: "用户名超过32位",
			body: `{"username":"` + strings.Repeat("a", 33) + `","password":"password123"}`,
		},
		{
			name: "密码超过255位",
			body: `{"username":"testuser","password":"` + strings.Repeat("a", 256) + `"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 参数校验失败时应直接返回，不应查询用户或签发令牌。
			h := handler.NewUserHandler(nil, nil)
			router := gin.New()
			router.POST("/login", h.Login)

			req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("期望状态码 %d，实际为 %d，响应：%s", http.StatusBadRequest, recorder.Code, recorder.Body.String())
			}
			if !strings.Contains(recorder.Body.String(), "用户名或密码超出服务范围") {
				t.Fatalf("响应未包含预期错误信息，实际响应：%s", recorder.Body.String())
			}
		})
	}
}
