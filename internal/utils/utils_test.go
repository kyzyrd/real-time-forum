package utils

import (
	"context"
	"forum/internal/models"
	"os"
	"testing"
)

//--------------------------------------------------------------------------------------|

func TestGetenv(t *testing.T) {
	key := "TEST_ENV_VAR"
	expectedVal := "test_value"
	defaultVal := "default_value"

	// Test with existing env var
	os.Setenv(key, expectedVal)
	defer os.Unsetenv(key)
	if val := Getenv(key, defaultVal); val != expectedVal {
		t.Errorf("Getenv() = %s, want %s", val, expectedVal)
	}

	// Test with non-existing env var
	if val := Getenv("NON_EXISTENT", defaultVal); val != defaultVal {
		t.Errorf("Getenv() = %s, want %s", val, defaultVal)
	}
}

//--------------------------------------------------------------------------------------|

func TestGetIntEnv(t *testing.T) {
	key := "TEST_INT_VAR"
	expectedVal := 123
	defaultVal := 456

	// Test with valid int env var
	os.Setenv(key, "123")
	defer os.Unsetenv(key)
	if val := GetIntEnv(key, defaultVal); val != expectedVal {
		t.Errorf("GetIntEnv() = %d, want %d", val, expectedVal)
	}

	// Test with invalid int env var
	os.Setenv(key, "invalid")
	if val := GetIntEnv(key, defaultVal); val != defaultVal {
		t.Errorf("GetIntEnv() = %d, want %d", val, defaultVal)
	}

	// Test with non-existing env var
	if val := GetIntEnv("NON_EXISTENT", defaultVal); val != defaultVal {
		t.Errorf("GetIntEnv() = %d, want %d", val, defaultVal)
	}
}

//--------------------------------------------------------------------------------------|

func TestParseInt(t *testing.T) {
	tests := []struct {
		input     string
		expected  int
		expectErr bool
	}{
		{"123", 123, false},
		{"-456", -456, false},
		{"0", 0, false},
		{"invalid", 0, true},
		{"", 0, true},
	}

	for _, tt := range tests {
		val, err := ParseInt(tt.input)
		if (err != nil) != tt.expectErr {
			t.Errorf("ParseInt(%s) unexpected error status: %v", tt.input, err)
		}
		if val != tt.expected {
			t.Errorf("ParseInt(%s) = %d, want %d", tt.input, val, tt.expected)
		}
	}
}

//--------------------------------------------------------------------------------------|

func TestLoadEnv(t *testing.T) {
	tmpFile := "test.env"
	content := "KEY1=VALUE1\n# COMMENT\nKEY2=\"VALUE2\"\nKEY3='VALUE3'\nINVALID_LINE"

	err := os.WriteFile(tmpFile, []byte(content), 0644)
	if err != nil {
		t.Fatalf("Failed to create temp env file: %v", err)
	}
	defer os.Remove(tmpFile)

	err = LoadEnv(tmpFile)
	if err != nil {
		t.Errorf("LoadEnv() error = %v, want nil", err)
	}

	if val := os.Getenv("KEY1"); val != "VALUE1" {
		t.Errorf("KEY1 = %s, want VALUE1", val)
	}
	if val := os.Getenv("KEY2"); val != "VALUE2" {
		t.Errorf("KEY2 = %s, want VALUE2", val)
	}
	if val := os.Getenv("KEY3"); val != "VALUE3" {
		t.Errorf("KEY3 = %s, want VALUE3", val)
	}

	// Test non-existent file
	err = LoadEnv("non_existent.env")
	if err == nil {
		t.Error("LoadEnv() expected error for non-existent file, got nil")
	}
}

//--------------------------------------------------------------------------------------|

func TestGetUserID(t *testing.T) {
	// Identity in context case
	identity := &models.UserIdentity{ID: 42}
	ctx := context.WithValue(context.Background(), models.UserKey, identity)
	if id := GetUserID(ctx, nil, nil); id != 42 {
		t.Errorf("GetUserID with identity context = %d, want 42", id)
	}

	// Empty context
	if id := GetUserID(context.Background(), nil, nil); id != 0 {
		t.Errorf("GetUserID with empty context = %d, want 0", id)
	}
}

//--------------------------------------------------------------------------------------|

func TestIsLoggedIn(t *testing.T) {
	identity := &models.UserIdentity{ID: 42}
	ctx := context.WithValue(context.Background(), models.UserKey, identity)
	if !IsLoggedIn(ctx, nil, nil) {
		t.Error("IsLoggedIn expected true for user in context")
	}

	if IsLoggedIn(context.Background(), nil, nil) {
		t.Error("IsLoggedIn expected false for empty context")
	}
}
