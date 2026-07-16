package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xrlnewman/eduflow-admin/server/internal/config"
	"github.com/xrlnewman/eduflow-admin/server/internal/transport/httpapi"
)

func TestEducationRoutesExposePaginatedDemoData(t *testing.T) {
	r := httpapi.NewRouter(config.Config{JWTSecret: "test-secret", CORSOrigins: "*"})
	login := httptest.NewRecorder()
	r.ServeHTTP(login, jsonRequest(http.MethodPost, "/api/v1/auth/login", `{"phone":"13900000000","password":"demo123456"}`, ""))
	if login.Code != http.StatusOK {
		t.Fatalf("login status = %d, body = %s", login.Code, login.Body.String())
	}
	var loginEnvelope struct {
		Data struct {
			AccessToken string `json:"accessToken"`
		} `json:"data"`
	}
	if err := json.Unmarshal(login.Body.Bytes(), &loginEnvelope); err != nil {
		t.Fatal(err)
	}
	if loginEnvelope.Data.AccessToken == "" {
		t.Fatal("expected access token")
	}

	unauthorized := httptest.NewRecorder()
	r.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d", unauthorized.Code)
	}

	request := httptest.NewRequest(http.MethodGet, "/api/v1/courses?page=1&pageSize=2", nil)
	request.Header.Set("Authorization", "Bearer "+loginEnvelope.Data.AccessToken)
	response := httptest.NewRecorder()
	r.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("courses status = %d, body = %s", response.Code, response.Body.String())
	}
	var envelope struct {
		Code int `json:"code"`
		Data struct {
			List     []map[string]any `json:"list"`
			Total    int              `json:"total"`
			Page     int              `json:"page"`
			PageSize int              `json:"pageSize"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if envelope.Code != 0 || len(envelope.Data.List) != 2 || envelope.Data.Total != 4 || envelope.Data.PageSize != 2 {
		t.Fatalf("unexpected courses envelope: %+v", envelope)
	}
}

func TestEducationWritesAreIdempotent(t *testing.T) {
	r := httpapi.NewRouter(config.Config{JWTSecret: "test-secret"})
	token := loginToken(t, r)
	first := httptest.NewRecorder()
	firstRequest := jsonRequest(http.MethodPost, "/api/v1/enrollments", `{"courseId":"course-english"}`, token)
	firstRequest.Header.Set("Idempotency-Key", "enroll-demo-1")
	r.ServeHTTP(first, firstRequest)
	second := httptest.NewRecorder()
	secondRequest := jsonRequest(http.MethodPost, "/api/v1/enrollments", `{"courseId":"course-english"}`, token)
	secondRequest.Header.Set("Idempotency-Key", "enroll-demo-1")
	r.ServeHTTP(second, secondRequest)
	if first.Code != http.StatusCreated || second.Code != http.StatusOK {
		t.Fatalf("statuses = %d/%d; bodies = %s / %s", first.Code, second.Code, first.Body.String(), second.Body.String())
	}
	var one, two struct {
		Data map[string]any `json:"data"`
	}
	_ = json.Unmarshal(first.Body.Bytes(), &one)
	_ = json.Unmarshal(second.Body.Bytes(), &two)
	if one.Data["id"] != two.Data["id"] {
		t.Fatalf("idempotent result changed: %v / %v", one.Data, two.Data)
	}
}

func jsonRequest(method, path, body, token string) *http.Request {
	request := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	return request
}

func loginToken(t *testing.T, r http.Handler) string {
	t.Helper()
	response := httptest.NewRecorder()
	r.ServeHTTP(response, jsonRequest(http.MethodPost, "/api/v1/auth/login", `{"phone":"13900000000","password":"demo123456"}`, ""))
	var envelope struct {
		Data struct {
			AccessToken string `json:"accessToken"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	return envelope.Data.AccessToken
}
