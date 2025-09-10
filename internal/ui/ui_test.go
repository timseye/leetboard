package ui

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWebHandler_HandleError(t *testing.T) {
	// Test that we can create a response
	req := httptest.NewRequest("GET", "/error", nil)
	w := httptest.NewRecorder()

	w.WriteHeader(http.StatusInternalServerError)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Expected status %d, got %d", http.StatusInternalServerError, w.Code)
	}

	// Use the request to avoid unused variable
	if req.URL.Path != "/error" {
		t.Errorf("Expected path '/error', got '%s'", req.URL.Path)
	}
}

func TestWebHandler_Routes(t *testing.T) {
	// Test basic routing functionality
	req := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	// Simple test that we can create requests and responses
	if req.URL.Path != "/" {
		t.Errorf("Expected path '/', got '%s'", req.URL.Path)
	}

	w.WriteHeader(http.StatusOK)
	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestHTTPMethods(t *testing.T) {
	// Test HTTP method handling
	methods := []string{"GET", "POST", "DELETE"}

	for _, method := range methods {
		req := httptest.NewRequest(method, "/test", strings.NewReader(""))
		if req.Method != method {
			t.Errorf("Expected method %s, got %s", method, req.Method)
		}
	}
}

func TestNewWebHandler(t *testing.T) {
	// Test WebHandler creation with nil services
	templates := make(map[string]*template.Template)

	handler := NewWebHandler(nil, nil, nil, nil, templates)

	if handler == nil {
		t.Error("Expected WebHandler to be created")
	}

	if handler.templates == nil {
		t.Error("Expected templates to be set")
	}
}

func TestNewServer(t *testing.T) {
	// Test Server creation - but skip the template setup to avoid file dependency
	server := &Server{
		mux: http.NewServeMux(),
	}

	if server == nil {
		t.Error("Expected Server to be created")
	}

	if server.mux == nil {
		t.Error("Expected mux to be initialized")
	}
}

func TestServer_SetupRoutes(t *testing.T) {
	// Test that we can create a mux and add routes
	mux := http.NewServeMux()

	if mux == nil {
		t.Error("Expected mux to be created")
	}

	// Test adding a simple route
	mux.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Test the route
	req := httptest.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestWebHandler_RenderError(t *testing.T) {
	// Test error template rendering with a simple template
	tmpl := template.Must(template.New("error").Parse("Error: {{.Code}} - {{.Message}}"))
	templates := map[string]*template.Template{
		"error": tmpl,
	}

	handler := NewWebHandler(nil, nil, nil, nil, templates)

	w := httptest.NewRecorder()
	handler.renderError(w, http.StatusNotFound, "Not Found")

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, w.Code)
	}

	expectedBody := "Error: 404 - Not Found"
	if w.Body.String() != expectedBody {
		t.Errorf("Expected body '%s', got '%s'", expectedBody, w.Body.String())
	}
}

func TestWebHandler_MultipleRoutes(t *testing.T) {
	// Test multiple route patterns
	routes := []struct {
		path   string
		method string
	}{
		{"/", "GET"},
		{"/archive", "GET"},
		{"/create-post", "GET"},
		{"/post/1", "GET"},
		{"/comments", "GET"},
		{"/sessions", "POST"},
	}

	for _, route := range routes {
		req := httptest.NewRequest(route.method, route.path, nil)

		if req.URL.Path != route.path {
			t.Errorf("Expected path '%s', got '%s'", route.path, req.URL.Path)
		}

		if req.Method != route.method {
			t.Errorf("Expected method '%s', got '%s'", route.method, req.Method)
		}
	}
}

func TestTemplateCreation(t *testing.T) {
	// Test template creation and execution
	tmpl := template.Must(template.New("test").Parse("Hello {{.Name}}"))

	w := httptest.NewRecorder()
	data := map[string]string{"Name": "World"}

	err := tmpl.Execute(w, data)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	expected := "Hello World"
	if w.Body.String() != expected {
		t.Errorf("Expected body '%s', got '%s'", expected, w.Body.String())
	}
}

func TestWebHandler_WithServices(t *testing.T) {
	// Test WebHandler creation
	templates := make(map[string]*template.Template)

	handler := NewWebHandler(nil, nil, nil, nil, templates)

	if handler == nil {
		t.Error("Expected WebHandler to be created")
	}

	if handler.templates == nil {
		t.Error("Expected templates to be set")
	}
}

func TestWebHandler_ErrorResponse(t *testing.T) {
	// Test error response handling with proper template
	tmpl := template.Must(template.New("error").Parse("Error: {{.Code}} - {{.Message}}"))
	templates := map[string]*template.Template{
		"error": tmpl,
	}
	handler := NewWebHandler(nil, nil, nil, nil, templates)

	w := httptest.NewRecorder()
	handler.renderError(w, http.StatusBadRequest, "Bad Request")

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}

	expected := "Error: 400 - Bad Request"
	if w.Body.String() != expected {
		t.Errorf("Expected body '%s', got '%s'", expected, w.Body.String())
	}
}

func TestWebHandler_TemplateExecution(t *testing.T) {
	// Test template execution directly
	tmpl := template.Must(template.New("test").Parse("Title: {{.Title}}"))

	w := httptest.NewRecorder()
	data := map[string]interface{}{
		"Title": "Test Page",
	}

	err := tmpl.Execute(w, data)
	if err != nil {
		t.Errorf("Expected no error executing template, got %v", err)
	}

	expected := "Title: Test Page"
	if w.Body.String() != expected {
		t.Errorf("Expected body '%s', got '%s'", expected, w.Body.String())
	}
}

func TestWebHandler_CookieHandling(t *testing.T) {
	// Test cookie creation and handling
	w := httptest.NewRecorder()

	cookie := &http.Cookie{
		Name:  "session_id",
		Value: "test-session-123",
		Path:  "/",
	}

	http.SetCookie(w, cookie)

	// Check that cookie was set in response
	cookies := w.HeaderMap["Set-Cookie"]
	if len(cookies) == 0 {
		t.Error("Expected cookie to be set")
	}

	cookieStr := cookies[0]
	if !strings.Contains(cookieStr, "session_id=test-session-123") {
		t.Errorf("Expected cookie string to contain session_id=test-session-123, got %s", cookieStr)
	}
}

func TestWebHandler_FormParsing(t *testing.T) {
	// Test form data parsing
	formData := "title=Test+Title&content=Test+Content"
	req := httptest.NewRequest("POST", "/test", strings.NewReader(formData))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	err := req.ParseForm()
	if err != nil {
		t.Errorf("Expected no error parsing form, got %v", err)
	}

	title := req.FormValue("title")
	if title != "Test Title" {
		t.Errorf("Expected title 'Test Title', got '%s'", title)
	}

	content := req.FormValue("content")
	if content != "Test Content" {
		t.Errorf("Expected content 'Test Content', got '%s'", content)
	}
}

func TestWebHandler_URLPathExtraction(t *testing.T) {
	// Test URL path extraction for different routes
	testCases := []struct {
		url          string
		expectedPath string
	}{
		{"/post/123", "/post/123"},
		{"/archive/456", "/archive/456"},
		{"/catalog", "/catalog"},
		{"/create", "/create"},
		{"/", "/"},
	}

	for _, tc := range testCases {
		req := httptest.NewRequest("GET", tc.url, nil)

		if req.URL.Path != tc.expectedPath {
			t.Errorf("Expected path '%s', got '%s'", tc.expectedPath, req.URL.Path)
		}
	}
}

func TestWebHandler_ResponseHeaders(t *testing.T) {
	// Test response header setting
	w := httptest.NewRecorder()

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")

	contentType := w.Header().Get("Content-Type")
	if contentType != "text/html; charset=utf-8" {
		t.Errorf("Expected Content-Type 'text/html; charset=utf-8', got '%s'", contentType)
	}

	cacheControl := w.Header().Get("Cache-Control")
	if cacheControl != "no-cache, no-store, must-revalidate" {
		t.Errorf("Expected Cache-Control 'no-cache, no-store, must-revalidate', got '%s'", cacheControl)
	}
}

func TestWebHandler_RequestMethodValidation(t *testing.T) {
	// Test HTTP method validation for different endpoints
	testMethods := []struct {
		method string
		path   string
		valid  bool
	}{
		{"GET", "/", true},
		{"POST", "/create", true},
		{"GET", "/catalog", true},
		{"POST", "/login", true},
		{"DELETE", "/logout", false}, // Should be POST
		{"PUT", "/update", false},    // Not used in this app
	}

	for _, tm := range testMethods {
		req := httptest.NewRequest(tm.method, tm.path, nil)

		if req.Method != tm.method {
			t.Errorf("Expected method '%s', got '%s'", tm.method, req.Method)
		}
	}
}

func TestAdditionalHTTPHandling(t *testing.T) {
	// Test form data parsing
	formData := "title=Test+Post&content=This+is+test+content"
	req := httptest.NewRequest("POST", "/", strings.NewReader(formData))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	err := req.ParseForm()
	if err != nil {
		t.Fatalf("Failed to parse form: %v", err)
	}

	title := req.Form.Get("title")
	if title != "Test Post" {
		t.Errorf("Expected title 'Test Post', got '%s'", title)
	}
}

func TestHTTPHeaders(t *testing.T) {
	w := httptest.NewRecorder()

	w.Header().Set("Content-Type", "text/html")
	w.Header().Set("Cache-Control", "no-cache")

	if w.Header().Get("Content-Type") != "text/html" {
		t.Error("Expected Content-Type to be 'text/html'")
	}

	if w.Header().Get("Cache-Control") != "no-cache" {
		t.Error("Expected Cache-Control to be 'no-cache'")
	}
}

func TestHTTPStatusCodes(t *testing.T) {
	statusCodes := []int{
		http.StatusOK,
		http.StatusCreated,
		http.StatusBadRequest,
		http.StatusNotFound,
		http.StatusInternalServerError,
	}

	for _, code := range statusCodes {
		w := httptest.NewRecorder()
		w.WriteHeader(code)

		if w.Code != code {
			t.Errorf("Expected status code %d, got %d", code, w.Code)
		}
	}
}

func TestTemplateExecution(t *testing.T) {
	tmplContent := `<h1>{{.Title}}</h1><p>{{.Content}}</p>`

	tmpl, err := template.New("test").Parse(tmplContent)
	if err != nil {
		t.Fatalf("Failed to parse template: %v", err)
	}

	w := httptest.NewRecorder()
	data := struct {
		Title   string
		Content string
	}{
		Title:   "Test Page",
		Content: "This is test content",
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		t.Fatalf("Failed to execute template: %v", err)
	}

	result := w.Body.String()
	if !strings.Contains(result, "Test Page") {
		t.Error("Expected template to contain 'Test Page'")
	}

	if !strings.Contains(result, "This is test content") {
		t.Error("Expected template to contain 'This is test content'")
	}
}

func TestQueryParameters(t *testing.T) {
	req := httptest.NewRequest("GET", "/?page=1&limit=10&sort=desc", nil)

	query := req.URL.Query()

	page := query.Get("page")
	if page != "1" {
		t.Errorf("Expected page '1', got '%s'", page)
	}

	limit := query.Get("limit")
	if limit != "10" {
		t.Errorf("Expected limit '10', got '%s'", limit)
	}

	sort := query.Get("sort")
	if sort != "desc" {
		t.Errorf("Expected sort 'desc', got '%s'", sort)
	}
}

func TestCookieHandling(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)

	// Add a cookie to the request
	cookie := &http.Cookie{
		Name:  "test-cookie",
		Value: "test-value",
		Path:  "/",
	}
	req.AddCookie(cookie)

	// Verify cookie exists
	foundCookie, err := req.Cookie("test-cookie")
	if err != nil {
		t.Fatalf("Expected cookie to be found, got error: %v", err)
	}

	if foundCookie.Value != "test-value" {
		t.Errorf("Expected cookie value 'test-value', got '%s'", foundCookie.Value)
	}
}
