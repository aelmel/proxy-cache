package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"proxy-cache/server"
)

func TestServer_FetchHandler(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("test response data"))
	}))
	defer testServer.Close()

	srv := server.NewServer()

	req := httptest.NewRequest("GET", "/fetch?url="+testServer.URL, nil)
	w := httptest.NewRecorder()
	srv.FetchHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Body.String() != "test response data" {
		t.Errorf("Expected 'test response data', got %s", w.Body.String())
	}

	req = httptest.NewRequest("GET", "/fetch?url="+testServer.URL, nil)
	w = httptest.NewRecorder()
	srv.FetchHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Body.String() != "test response data" {
		t.Errorf("Expected 'test response data', got %s", w.Body.String())
	}
}

func TestServer_FetchHandler_MissingURL(t *testing.T) {
	srv := server.NewServer()

	req := httptest.NewRequest("GET", "/fetch", nil)
	w := httptest.NewRecorder()
	srv.FetchHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}

	var errorResp server.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatal("Failed to parse error response")
	}

	if errorResp.Error != "url parameter is required" {
		t.Errorf("Expected 'url parameter is required', got %s", errorResp.Error)
	}
}

func TestServer_FetchHandler_WrongMethod(t *testing.T) {
	srv := server.NewServer()

	req := httptest.NewRequest("POST", "/fetch?url=example.com", nil)
	w := httptest.NewRecorder()
	srv.FetchHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

func TestServer_StatsHandler(t *testing.T) {
	srv := server.NewServer()

	req := httptest.NewRequest("GET", "/stats", nil)
	w := httptest.NewRecorder()
	srv.StatsHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var statsResp server.StatsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &statsResp); err != nil {
		t.Fatal("Failed to parse stats response")
	}

	if statsResp.Hits != 0 {
		t.Errorf("Expected 0 hits, got %d", statsResp.Hits)
	}
	if statsResp.Misses != 0 {
		t.Errorf("Expected 0 misses, got %d", statsResp.Misses)
	}
}

func TestServer_ClearHandler(t *testing.T) {
	srv := server.NewServer()

	req := httptest.NewRequest("POST", "/clear", nil)
	w := httptest.NewRecorder()
	srv.ClearHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal("Failed to parse clear response")
	}

	if resp["message"] != "cache cleared" {
		t.Errorf("Expected 'cache cleared', got %s", resp["message"])
	}
}

func TestServer_ClearHandler_WrongMethod(t *testing.T) {
	srv := server.NewServer()

	req := httptest.NewRequest("GET", "/clear", nil)
	w := httptest.NewRecorder()
	srv.ClearHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

func TestServer_HealthHandler(t *testing.T) {
	srv := server.NewServer()

	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	srv.HealthHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Body.String() != "OK" {
		t.Errorf("Expected 'OK', got %s", w.Body.String())
	}
}

func TestServer_Router(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("router test"))
	}))
	defer testServer.Close()

	srv := server.NewServer()

	req := httptest.NewRequest("GET", "/fetch?url="+testServer.URL, nil)
	w := httptest.NewRecorder()
	srv.Router(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Body.String() != "router test" {
		t.Errorf("Expected 'router test', got %s", w.Body.String())
	}

	req = httptest.NewRequest("GET", "/stats", nil)
	w = httptest.NewRecorder()
	srv.Router(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	req = httptest.NewRequest("GET", "/unknown", nil)
	w = httptest.NewRecorder()
	srv.Router(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}

	var errorResp server.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &errorResp); err != nil {
		t.Fatal("Failed to parse error response")
	}

	if errorResp.Error != "not found" {
		t.Errorf("Expected 'not found', got %s", errorResp.Error)
	}
}

func TestServer_Integration_CacheStats(t *testing.T) {
	callCount := 0
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("integration test data"))
	}))
	defer testServer.Close()

	srv := server.NewServer()

	req := httptest.NewRequest("GET", "/fetch?url="+testServer.URL, nil)
	w := httptest.NewRecorder()
	srv.Router(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}

	req = httptest.NewRequest("GET", "/stats", nil)
	w = httptest.NewRecorder()
	srv.Router(w, req)

	var stats server.StatsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil {
		t.Fatal("Failed to parse stats response")
	}

	if stats.Hits != 0 || stats.Misses != 1 {
		t.Errorf("After first fetch: expected 0 hits, 1 miss, got %d hits, %d misses", stats.Hits, stats.Misses)
	}

	req = httptest.NewRequest("GET", "/fetch?url="+testServer.URL, nil)
	w = httptest.NewRecorder()
	srv.Router(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", w.Code)
	}

	req = httptest.NewRequest("GET", "/stats", nil)
	w = httptest.NewRecorder()
	srv.Router(w, req)

	if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil {
		t.Fatal("Failed to parse stats response")
	}

	if stats.Hits != 1 || stats.Misses != 1 {
		t.Errorf("After second fetch: expected 1 hit, 1 miss, got %d hits, %d misses", stats.Hits, stats.Misses)
	}

	if callCount != 1 {
		t.Errorf("Expected test server to be called once, got %d calls", callCount)
	}
}

func TestServer_FetchHandler_WithQueryParams(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.RawQuery
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("query=" + query))
	}))
	defer testServer.Close()

	srv := server.NewServer()

	// Test with single query parameter
	testURL := testServer.URL + "?param1=value1"
	req := httptest.NewRequest("GET", "/fetch?url="+url.QueryEscape(testURL), nil)
	w := httptest.NewRecorder()
	srv.FetchHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	if w.Body.String() != "query=param1=value1" {
		t.Errorf("Expected 'query=param1=value1', got %s", w.Body.String())
	}

	// Test with multiple query parameters (need to URL encode the entire target URL)
	testURL2 := testServer.URL + "?name=john&age=30&city=New%20York"
	req = httptest.NewRequest("GET", "/fetch?url="+url.QueryEscape(testURL2), nil)
	w = httptest.NewRecorder()
	srv.FetchHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	expectedQuery := "query=name=john&age=30&city=New%20York"
	if w.Body.String() != expectedQuery {
		t.Errorf("Expected '%s', got %s", expectedQuery, w.Body.String())
	}
}

func TestServer_FetchHandler_URLEncoding(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := "path=" + r.URL.Path + "&query=" + r.URL.RawQuery
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(response))
	}))
	defer testServer.Close()

	srv := server.NewServer()

	testURL := testServer.URL + "/api/search?q=hello%20world&filter=type%3Auser"
	req := httptest.NewRequest("GET", "/fetch?url="+url.QueryEscape(testURL), nil)
	w := httptest.NewRecorder()
	srv.FetchHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	expectedResponse := "path=/api/search&query=q=hello%20world&filter=type%3Auser"
	if w.Body.String() != expectedResponse {
		t.Errorf("Expected '%s', got %s", expectedResponse, w.Body.String())
	}
}

func TestServer_FetchHandler_CacheWithQueryParams(t *testing.T) {
	callCount := 0
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if r.URL.Query().Get("type") == "json" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"message":"json response"}`))
		} else {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("text response"))
		}
	}))
	defer testServer.Close()

	srv := server.NewServer()

	jsonURL := testServer.URL + "?type=json"
	req := httptest.NewRequest("GET", "/fetch?url="+jsonURL, nil)
	w := httptest.NewRecorder()
	srv.FetchHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
	if w.Body.String() != `{"message":"json response"}` {
		t.Errorf("Expected JSON response, got %s", w.Body.String())
	}

	textURL := testServer.URL + "?type=text"
	req = httptest.NewRequest("GET", "/fetch?url="+textURL, nil)
	w = httptest.NewRecorder()
	srv.FetchHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
	if w.Body.String() != "text response" {
		t.Errorf("Expected text response, got %s", w.Body.String())
	}

	req = httptest.NewRequest("GET", "/fetch?url="+jsonURL, nil)
	w = httptest.NewRecorder()
	srv.FetchHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
	if w.Body.String() != `{"message":"json response"}` {
		t.Errorf("Expected cached JSON response, got %s", w.Body.String())
	}

	if callCount != 2 {
		t.Errorf("Expected 2 server calls, got %d", callCount)
	}

	req = httptest.NewRequest("GET", "/stats", nil)
	w = httptest.NewRecorder()
	srv.StatsHandler(w, req)

	var stats server.StatsResponse
	if err := json.Unmarshal(w.Body.Bytes(), &stats); err != nil {
		t.Fatal("Failed to parse stats response")
	}

	if stats.Hits != 1 || stats.Misses != 2 {
		t.Errorf("Expected 1 hit, 2 misses, got %d hits, %d misses", stats.Hits, stats.Misses)
	}
}

func TestServer_FetchHandler_ComplexQueryParams(t *testing.T) {
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values := r.URL.Query()
		response := "search=" + values.Get("search") + "&limit=" + values.Get("limit") + "&tags=" + values.Get("tags")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(response))
	}))
	defer testServer.Close()

	srv := server.NewServer()

	complexURL := testServer.URL + "?search=hello+world&limit=10&tags=go,http,cache&sort=date"
	req := httptest.NewRequest("GET", "/fetch?url="+url.QueryEscape(complexURL), nil)
	w := httptest.NewRecorder()
	srv.FetchHandler(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	expectedResponse := "search=hello world&limit=10&tags=go,http,cache"
	if w.Body.String() != expectedResponse {
		t.Errorf("Expected '%s', got '%s'", expectedResponse, w.Body.String())
	}
}
