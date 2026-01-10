// Package auth provides authentication and authorization functionality
// including user registration, login, logout, session management,
// and OAuth integration with Google and GitHub providers.
package auth

import (
	"context"
	"encoding/json"
	"forum/internal/models"
	"forum/internal/testutil"
	"forum/internal/web"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

//--------------------------------------------------------------------------------------|

// TestHandler_OAuthLoginRedirects verifies that the OAuth login handlers
// correctly construct redirect URLs for Google and GitHub.
func TestHandler_OAuthLoginRedirects(t *testing.T) {
	mockRepo := &testutil.MockAuthRepo{
		RegisterFunc: func(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error) {
			return nil, nil
		},
	}
	h := &Handler{
		UseCase: NewUseCase(mockRepo, nil, nil),
		OAuthCfg: OAuthConfig{
			GoogleClientID:    "test-client-id",
			GoogleRedirectURI: "http://localhost/callback",
			GithubClientID:    "gh-id",
		},
	}

	t.Run("Google Login Redirect", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/auth/google", nil)
		w := httptest.NewRecorder()
		err := h.GoogleLogin(w, req, &models.UserIdentity{})
		if err != nil {
			t.Fatalf("GoogleLogin error: %v", err)
		}
		if w.Code != http.StatusTemporaryRedirect {
			t.Errorf("GoogleLogin status = %v, want %v", w.Code, http.StatusTemporaryRedirect)
		}
	})

	t.Run("Github Login Redirect", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/auth/github", nil)
		w := httptest.NewRecorder()
		err := h.GithubLogin(w, req, &models.UserIdentity{})
		if err != nil {
			t.Fatalf("GithubLogin error: %v", err)
		}
		if w.Code != http.StatusTemporaryRedirect {
			t.Errorf("GithubLogin status = %v, want %v", w.Code, http.StatusTemporaryRedirect)
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestHandler_handleOAuthLogin integration tests the core OAuth processing logic,
// checking both login (existing user) and registration (new user) flows.
func TestHandler_handleOAuthLogin(t *testing.T) {
	t.Run("Existing User by OAuth ID", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			GetByOAuthIDFunc: func(ctx context.Context, provider, oauthID string) (*models.User, error) {
				return &models.User{ID: testutil.TestUserID, Role: models.RoleUser}, nil
			},
			RegisterFunc: func(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error) {
				return nil, nil
			},
		}

		h, _, cleanup := setupTestHandler(t, mockRepo)
		defer cleanup()

		req := httptest.NewRequest("GET", "/", nil)
		w := httptest.NewRecorder()

		oUser := OAuthUser{Sub: "111692874957311578444", Email: "test@example.com"}
		err := h.handleOAuthLogin(w, req, "google", oUser)
		if err != nil {
			t.Fatalf("handleOAuthLogin error: %v", err)
		}

		if w.Code != http.StatusSeeOther {
			t.Errorf("handleOAuthLogin status = %v, want %v", w.Code, http.StatusSeeOther)
		}
	})

	t.Run("New User creation", func(t *testing.T) {
		mockRepo := &testutil.MockAuthRepo{
			GetByOAuthIDFunc: func(ctx context.Context, provider, oauthID string) (*models.User, error) {
				return nil, nil
			},
			GetByEmailFunc: func(ctx context.Context, email string) (*models.User, error) {
				return nil, nil
			},
			CreateOAuthUserFunc: func(ctx context.Context, username, email, provider, oauthID string) (*models.User, error) {
				return &models.User{ID: testutil.TestUserID2, Role: models.RoleUser}, nil
			},
			RegisterFunc: func(ctx context.Context, email, username, password string, age int, gender, firstName, lastName string) (*models.User, error) {
				return &models.User{ID: testutil.TestUserID2, Role: models.RoleUser}, nil
			},
		}

		h, _, cleanup := setupTestHandler(t, mockRepo)
		defer cleanup()

		req := httptest.NewRequest("GET", "/", nil)
		w := httptest.NewRecorder()

		oUser := OAuthUser{ID: json.Number("123"), Email: "new@example.com", Name: "New User"}
		err := h.handleOAuthLogin(w, req, "github", oUser)
		if err != nil {
			t.Fatalf("handleOAuthLogin error: %v", err)
		}

		if w.Code != http.StatusSeeOther {
			t.Errorf("handleOAuthLogin status = %v, want %v", w.Code, http.StatusSeeOther)
		}
	})
}

//--------------------------------------------------------------------------------------|

// TestHandler_OAuthCallbacks_NoCode ensures that OAuth callback endpoints
// correctly reject requests missing the authorization code.
func TestHandler_OAuthCallbacks_NoCode(t *testing.T) {
	h, _, cleanup := setupTestHandler(t, nil)
	defer cleanup()

	t.Run("Google Callback No Code", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/auth/google/callback", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.GoogleCallback)
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("GoogleCallback status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("Github Callback No Code", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/auth/github/callback", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.GithubCallback)
		wrapped(w, req)

		if w.Code != http.StatusBadRequest {
			t.Errorf("GithubCallback status = %v, want %v", w.Code, http.StatusBadRequest)
		}
	})

	t.Run("Google Callback Exchange Error", func(t *testing.T) {
		// Mock server that returns error
		tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer tokenServer.Close()
		oldURL := googleTokenURL
		googleTokenURL = tokenServer.URL
		defer func() { googleTokenURL = oldURL }()

		req := httptest.NewRequest("GET", "/auth/google/callback?code=abc", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.GoogleCallback)
		wrapped(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("GoogleCallback status = %v, want %v", w.Code, http.StatusInternalServerError)
		}
	})

	t.Run("Github Callback Exchange Error", func(t *testing.T) {
		// Mock server that returns error
		tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		}))
		defer tokenServer.Close()
		oldURL := githubTokenURL
		githubTokenURL = tokenServer.URL
		defer func() { githubTokenURL = oldURL }()

		req := httptest.NewRequest("GET", "/auth/github/callback?code=abc", nil)
		w := httptest.NewRecorder()
		wrapped := web.NewAppHandler(h.GithubCallback)
		wrapped(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Errorf("GithubCallback status = %v, want %v", w.Code, http.StatusInternalServerError)
		}
	})
}

//--------------------------------------------------------------------------------------|
// Exchange Tests (Merged from oauth_exchange_test.go)
//--------------------------------------------------------------------------------------|

// TestExchangeGoogleCode_Success validates the Google token exchange logic,
// simulating a successful flow with mocked token and user info endpoints.
func TestExchangeGoogleCode_Success(t *testing.T) {
	// Mock token server
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"access_token": "mock_google_token",
		})
	}))
	defer tokenServer.Close()

	// Mock user info server
	userServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(OAuthUser{
			Sub:   "111692874957311578444",
			Email: "test@google.com",
			Name:  "Google User",
		})
	}))
	defer userServer.Close()

	// Temporarily replace URLs for testing
	oldTokenURL := googleTokenURL
	oldUserURL := googleUserURL
	googleTokenURL = tokenServer.URL
	googleUserURL = userServer.URL
	defer func() {
		googleTokenURL = oldTokenURL
		googleUserURL = oldUserURL
	}()

	user, err := exchangeGoogleCode("test_code", "client_id", "client_secret", "redirect_uri")

	if err != nil {
		t.Fatalf("exchangeGoogleCode error = %v, want nil", err)
	}

	if user.Sub != "111692874957311578444" {
		t.Errorf("user.Sub = %v, want %v", user.Sub, "111692874957311578444")
	}

	if user.Email != "test@google.com" {
		t.Errorf("user.Email = %v, want %v", user.Email, "test@google.com")
	}
}

//--------------------------------------------------------------------------------------|

// TestExchangeGoogleCode_TokenError verifies error handling when the Google
// token endpoint returns a failure status.
func TestExchangeGoogleCode_TokenError(t *testing.T) {
	// Mock server that returns error
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("invalid request"))
	}))
	defer tokenServer.Close()

	oldTokenURL := googleTokenURL
	googleTokenURL = tokenServer.URL
	defer func() { googleTokenURL = oldTokenURL }()

	_, err := exchangeGoogleCode("bad_code", "client_id", "client_secret", "redirect_uri")

	if err == nil {
		t.Fatal("exchangeGoogleCode error = nil, want error")
	}
}

//--------------------------------------------------------------------------------------|

// TestExchangeGoogleCode_InvalidJSON ensures robustness against malformed
// JSON responses from Google endpoints.
func TestExchangeGoogleCode_InvalidJSON(t *testing.T) {
	// Mock server that returns invalid JSON
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not valid json {{{"))
	}))
	defer tokenServer.Close()

	oldTokenURL := googleTokenURL
	googleTokenURL = tokenServer.URL
	defer func() { googleTokenURL = oldTokenURL }()

	_, err := exchangeGoogleCode("test_code", "client_id", "client_secret", "redirect_uri")

	if err == nil {
		t.Fatal("exchangeGoogleCode error = nil, want JSON decode error")
	}
}

//--------------------------------------------------------------------------------------|

// TestExchangeGithubCode_Success tests the GitHub token exchange flow,
// validating correct parsing of user data.
func TestExchangeGithubCode_Success(t *testing.T) {
	// Mock token server
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"access_token": "mock_github_token",
		})
	}))
	defer tokenServer.Close()

	// Mock user info server
	userServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify Authorization header
		auth := r.Header.Get("Authorization")
		if !strings.Contains(auth, "mock_github_token") {
			t.Errorf("Authorization header = %v, want to contain mock_github_token", auth)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(OAuthUser{
			ID:    "789",
			Email: "test@github.com",
			Name:  "GitHub User",
		})
	}))
	defer userServer.Close()

	// Replace URLs for testing
	oldTokenURL := githubTokenURL
	oldUserURL := githubUserURL
	githubTokenURL = tokenServer.URL
	githubUserURL = userServer.URL
	defer func() {
		githubTokenURL = oldTokenURL
		githubUserURL = oldUserURL
	}()

	user, err := exchangeGithubCode("test_code", "gh_client_id", "gh_client_secret")

	if err != nil {
		t.Fatalf("exchangeGithubCode error = %v, want nil", err)
	}

	if user.ID != "789" {
		t.Errorf("user.ID = %v, want %v", user.ID, "789")
	}

	if user.Email != "test@github.com" {
		t.Errorf("user.Email = %v, want %v", user.Email, "test@github.com")
	}
}

//--------------------------------------------------------------------------------------|

// TestExchangeGithubCode_TokenError verifies proper error propagation
// when GitHub returns an unauthorized status.
func TestExchangeGithubCode_TokenError(t *testing.T) {
	// Mock server that returns error
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("unauthorized"))
	}))
	defer tokenServer.Close()

	oldTokenURL := githubTokenURL
	githubTokenURL = tokenServer.URL
	defer func() { githubTokenURL = oldTokenURL }()

	_, err := exchangeGithubCode("bad_code", "client_id", "client_secret")

	if err == nil {
		t.Fatal("exchangeGithubCode error = nil, want error")
	}
}

//--------------------------------------------------------------------------------------|

// TestExchangeGithubCode_InvalidJSON checks handling of invalid JSON responses
// from GitHub endpoints.
func TestExchangeGithubCode_InvalidJSON(t *testing.T) {
	// Mock server that returns invalid JSON
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("{invalid json}"))
	}))
	defer tokenServer.Close()

	oldTokenURL := githubTokenURL
	githubTokenURL = tokenServer.URL
	defer func() { githubTokenURL = oldTokenURL }()

	_, err := exchangeGithubCode("test_code", "client_id", "client_secret")

	if err == nil {
		t.Fatal("exchangeGithubCode error = nil, want JSON decode error")
	}
}

//--------------------------------------------------------------------------------------|

// TestExchangeGithubCode_EmailFetch tests the fallback mechanism for fetching
// a user's primary email address if it's not present in the initial profile response.
func TestExchangeGithubCode_EmailFetch(t *testing.T) {
	// Mock token server
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"access_token": "mock_token",
		})
	}))
	defer tokenServer.Close()

	// Mock user server (no email)
	userServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(OAuthUser{
			ID:    "999",
			Email: "", // No email
			Name:  "No Email User",
		})
	}))
	defer userServer.Close()

	// Mock email server
	emailServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode([]map[string]interface{}{
			{
				"email":   "fetched@github.com",
				"primary": true,
			},
		})
	}))
	defer emailServer.Close()

	oldTokenURL := githubTokenURL
	oldUserURL := githubUserURL
	oldEmailURL := githubEmailURL
	githubTokenURL = tokenServer.URL
	githubUserURL = userServer.URL
	githubEmailURL = emailServer.URL
	defer func() {
		githubTokenURL = oldTokenURL
		githubUserURL = oldUserURL
		githubEmailURL = oldEmailURL
	}()

	user, err := exchangeGithubCode("test_code", "client_id", "client_secret")

	if err != nil {
		t.Fatalf("exchangeGithubCode error = %v, want nil", err)
	}

	if user.Email != "fetched@github.com" {
		t.Errorf("user.Email = %v, want %v", user.Email, "fetched@github.com")
	}
}
