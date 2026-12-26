package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"itemsim-server/internal/config"

	"github.com/labstack/echo/v5"
)

func testServer(t *testing.T, dir string) *echo.Echo {
	t.Helper()
	e, err := newServer(&config.Config{ResourcesPath: dir, MetricsPassword: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	e.Logger = slog.New(slog.DiscardHandler)
	return e
}

func testResources(t *testing.T, file string, data any) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata")); err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(data)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, file), b, 0600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func request(t *testing.T, server http.Handler, req *http.Request, status int) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	if rec.Code != status {
		t.Fatalf("%s %.120s: HTTP %d, want %d: %.300s", req.Method, req.URL, rec.Code, status, rec.Body.String())
	}
	return rec
}

func get(t *testing.T, server http.Handler, path string, status int) *httptest.ResponseRecorder {
	t.Helper()
	return request(t, server, httptest.NewRequest(http.MethodGet, path, nil), status)
}

func getJSON[T any](t *testing.T, server http.Handler, path string) T {
	t.Helper()
	rec := get(t, server, path, http.StatusOK)
	if typ := rec.Header().Get("Content-Type"); strings.SplitN(typ, ";", 2)[0] != "application/json" {
		t.Fatalf("%s: Content-Type = %q", path, typ)
	}
	var result T
	if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return result
}

func checkJSON(t *testing.T, server http.Handler, path, expected string) {
	t.Helper()
	var want any
	if err := json.Unmarshal([]byte(expected), &want); err != nil {
		t.Fatal(err)
	}
	if got := getJSON[any](t, server, path); !reflect.DeepEqual(got, want) {
		t.Errorf("%s: got %v, want %v", path, got, want)
	}
}

func TestSystem(t *testing.T) {
	t.Run("서버가 정상적으로 시작하면 상태 확인 요청에 200을 반환한다", func(t *testing.T) {
		get(t, testServer(t, "testdata"), "/health", 200)
	})
	for _, tt := range []struct {
		name, auth string
		status     int
	}{
		{"인증 헤더가 없으면 메트릭 조회를 거부한다", "", 401},
		{"토큰이 비어 있으면 메트릭 조회를 거부한다", "Bearer ", 401},
		{"토큰이 틀리면 메트릭 조회를 거부한다", "Bearer wrong", 401},
		{"Bearer 접두사가 없으면 올바른 토큰도 거부한다", "secret", 401},
		{"올바른 Bearer 토큰으로 메트릭을 조회할 수 있다", "Bearer secret", 200},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/metrics", nil)
			if tt.auth != "" {
				req.Header.Set("Authorization", tt.auth)
			}
			request(t, testServer(t, "testdata"), req, tt.status)
		})
	}
	t.Run("상태 확인 요청이 Prometheus의 HTTP 요청 수에 기록된다", func(t *testing.T) {
		server := testServer(t, "testdata")
		get(t, server, "/health", http.StatusOK)
		req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
		req.Header.Set("Authorization", "Bearer secret")
		rec := request(t, server, req, http.StatusOK)
		for line := range strings.Lines(rec.Body.String()) {
			if strings.HasPrefix(line, "echo_requests_total{") && strings.Contains(line, `url="/health"`) {
				return
			}
		}
		t.Error("/health 요청 수가 누락됨")
	})
	t.Run("서버 토큰이 비어 있으면 빈 Bearer 토큰으로도 메트릭을 조회할 수 없다", func(t *testing.T) {
		e, err := newServer(&config.Config{ResourcesPath: "testdata"})
		if err != nil {
			t.Fatal(err)
		}
		e.Logger = slog.New(slog.DiscardHandler)
		req := httptest.NewRequest("GET", "/metrics", nil)
		req.Header.Set("Authorization", "Bearer ")
		request(t, e, req, 401)
	})
	t.Run("같은 검색을 반복해도 현재 요청의 출처만 허용한다", func(t *testing.T) {
		server := testServer(t, "testdata")
		for _, tt := range []struct{ origin, want string }{
			{"https://itemsim.com", "https://itemsim.com"},
			{"https://example.org", ""},
			{"https://itemsim.com", "https://itemsim.com"},
		} {
			req := httptest.NewRequest("GET", "/gears/search?query=실버", nil)
			req.Header.Set("Origin", tt.origin)
			rec := request(t, server, req, 200)
			if got := rec.Result().Header.Get("Access-Control-Allow-Origin"); got != tt.want {
				t.Errorf("origin %q: got %q, want %q", tt.origin, got, tt.want)
			}
		}
	})
	t.Run("허용된 출처의 사전 요청에 GET을 허용한다", func(t *testing.T) {
		req := httptest.NewRequest("OPTIONS", "/gears/search", nil)
		req.Header.Set("Origin", "https://itemsim.com")
		req.Header.Set("Access-Control-Request-Method", "GET")
		h := request(t, testServer(t, "testdata"), req, 204).Header()
		if h.Get("Access-Control-Allow-Origin") != "https://itemsim.com" || !strings.Contains(h.Get("Access-Control-Allow-Methods"), "GET") {
			t.Fatalf("CORS headers: %v", h)
		}
	})
}

func TestCatalog(t *testing.T) {
	t.Run("세트 ID별로 이름과 구성 장비 및 착용 개수별 효과를 반환한다", func(t *testing.T) {
		checkJSON(t, testServer(t, "testdata"), "/set-items", `{"7":{"name":"실버 세트","itemIds":[1190001,1190200],"effects":{"2":{"str":5}}}}`)
	})
	t.Run("중복 착용 제한 그룹별로 장비 ID와 이름을 반환한다", func(t *testing.T) {
		checkJSON(t, testServer(t, "testdata"), "/exclusive-equips", `{"3":{"itemIds":[1190001,1190200],"names":["실버 엠블렘","실버 하트"]}}`)
	})
}
