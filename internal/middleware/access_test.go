package middleware_test

import (
	"testing"

	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
)

func TestComposeACLPath(t *testing.T) {
	cases := []struct {
		mount string
		path  string
		want  string
	}{
		{"/auth", "/me", "/auth/me"},
		{"/auth", "/auth/me", "/auth/me"},
		{"/auth", "/api/v1/auth/me", "/api/v1/auth/me"},
		{"/auth", "/", "/auth"},
	}

	for _, tc := range cases {
		got := middleware.ComposeACLPath(tc.mount, tc.path)
		if got != tc.want {
			t.Fatalf("mount=%q path=%q: got %q want %q", tc.mount, tc.path, got, tc.want)
		}
	}
}
