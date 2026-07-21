package siteoauth_test

import (
	"testing"

	"hootrix-main-backend/service/siteoauth"
)

func TestGithubOAuthFromEnv(t *testing.T) {
	t.Setenv("HOOTRIX_PUBLIC_API_BASE_URL", "https://hootrix.com")
	t.Setenv("HOOTRIX_OAUTH_GITHUB_ENABLED", "true")
	t.Setenv("HOOTRIX_OAUTH_GITHUB_CLIENT_ID", "gh-id")
	t.Setenv("HOOTRIX_OAUTH_GITHUB_CLIENT_SECRET", "gh-secret")

	if !siteoauth.GithubOAuthConfigured() {
		t.Fatal("expected github oauth configured from env")
	}
	if got := siteoauth.GithubOAuthRedirectURI(); got != "https://hootrix.com/api/v1/auth/oauth/github/callback" {
		t.Fatalf("redirect uri = %q", got)
	}
}

func TestOAuthDisabledViaEnv(t *testing.T) {
	t.Setenv("HOOTRIX_OAUTH_GITHUB_ENABLED", "false")
	t.Setenv("HOOTRIX_OAUTH_GITHUB_CLIENT_ID", "gh-id")
	t.Setenv("HOOTRIX_OAUTH_GITHUB_CLIENT_SECRET", "gh-secret")

	if siteoauth.GithubOAuthConfigured() {
		t.Fatal("expected github oauth disabled via env")
	}
}

func TestGithubOAuthRedirectURIExplicitEnv(t *testing.T) {
	t.Setenv("HOOTRIX_OAUTH_GITHUB_REDIRECT_URI", "https://custom.example/api/v1/auth/oauth/github/callback")
	t.Setenv("HOOTRIX_PUBLIC_API_BASE_URL", "https://hootrix.com")

	if got := siteoauth.GithubOAuthRedirectURI(); got != "https://custom.example/api/v1/auth/oauth/github/callback" {
		t.Fatalf("redirect uri = %q", got)
	}
}
