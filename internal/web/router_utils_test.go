// Package web provides HTTP utilities including template rendering,
// error handling, image upload processing, and request parsing.
package web

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

//--------------------------------------------------------------------------------------|

// TestParseJSON verifies the JSON request parsing logic, ensuring it properly handles
// valid structures, incorrect content types, and malformed JSON bodies.
func TestParseJSON(t *testing.T) {
	type TestData struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}

	t.Run("Valid JSON", func(t *testing.T) {
		body, _ := json.Marshal(TestData{Name: "Test", Age: 25})
		req := httptest.NewRequest("POST", "/", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		var data TestData
		err := ParseJSON(req, &data)
		if err != nil {
			t.Errorf("ParseJSON() error = %v, want nil", err)
		}
		if data.Name != "Test" || data.Age != 25 {
			t.Errorf("ParseJSON() data = %+v, want {Name:Test Age:25}", data)
		}
	})

	t.Run("Invalid Content-Type", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/", nil)
		var data TestData
		err := ParseJSON(req, &data)
		if err == nil {
			t.Error("ParseJSON() error = nil, want error")
		}
	})

	t.Run("Invalid JSON", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/", bytes.NewBufferString("{invalid"))
		req.Header.Set("Content-Type", "application/json")
		var data TestData
		err := ParseJSON(req, &data)
		if err == nil {
			t.Error("ParseJSON() error = nil, want error")
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestQueryInt validates parsing integers from URL query parameters, checking correct
// retrieval, default value usage, and error handling for invalid formats.
func TestQueryInt(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		key        string
		defaultVal int
		want       int
	}{
		{"Valid Query", "/?id=123", "id", 0, 123},
		{"Missing Query", "/", "id", 10, 10},
		{"Invalid Query", "/?id=abc", "id", 5, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.url, nil)
			if got := QueryInt(req, tt.key, tt.defaultVal); got != tt.want {
				t.Errorf("QueryInt() = %v, want %v", got, tt.want)
			}
		})
	}
}

//--------------------------------------------------------------------------------------|

// TestFormInt verifies parsing integers from form data, ensuring it handles
// valid inputs, missing values, and invalid formats correctly.
func TestFormInt(t *testing.T) {
	t.Run("Valid Form Value", func(t *testing.T) {
		form := url.Values{}
		form.Add("id", "456")
		req := httptest.NewRequest("POST", "/", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		if got := FormInt(req, "id", 0); got != 456 {
			t.Errorf("FormInt() = %v, want 456", got)
		}
	})

	t.Run("Missing Form Value", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/", nil)
		if got := FormInt(req, "id", 99); got != 99 {
			t.Errorf("FormInt() = %v, want 99", got)
		}
	})

	t.Run("Invalid Form Value", func(t *testing.T) {
		form := url.Values{}
		form.Add("id", "xyz")
		req := httptest.NewRequest("POST", "/", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		if got := FormInt(req, "id", -1); got != -1 {
			t.Errorf("FormInt() = %v, want -1", got)
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestRouteInt checks the extraction of integer IDs from request paths,
// validating both correct IDs and proper error returns for non-integer segments.
func TestRouteInt(t *testing.T) {
	t.Run("Valid Route ID", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/posts/789", nil)
		got, err := RouteInt(req, 1)
		if err != nil {
			t.Errorf("RouteInt() error = %v, want nil", err)
		}
		if got != 789 {
			t.Errorf("RouteInt() = %v, want 789", got)
		}
	})

	t.Run("Invalid Route ID", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/posts/abc", nil)
		_, err := RouteInt(req, 1)
		if err == nil {
			t.Error("RouteInt() error = nil, want error")
		}
	})
}
