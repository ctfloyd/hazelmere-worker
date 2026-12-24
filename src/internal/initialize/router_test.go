package initialize

import (
	"fmt"
	"testing"

	"github.com/ctfloyd/hazelmere-commons/pkg/hz_handler"
)

func TestCleanRoutePattern(t *testing.T) {
	tests := []struct {
		name    string
		pattern string
		want    string
	}{
		{
			name:    "real uuid route pattern collapses to a clean template",
			pattern: fmt.Sprintf("/v1/group/{groupId:%s}/progress", hz_handler.RegexUuid),
			want:    "/v1/group/{groupId}/progress",
		},
		{
			name:    "user route with uuid regex collapses to a clean template",
			pattern: fmt.Sprintf("/v1/user/{userId:%s}", hz_handler.RegexUuid),
			want:    "/v1/user/{userId}",
		},
		{
			name:    "route with no params passes through unchanged",
			pattern: "/health",
			want:    "/health",
		},
		{
			name:    "route with no params and no leaf passes through unchanged",
			pattern: "/v1/group",
			want:    "/v1/group",
		},
		{
			name:    "param with no inline regex is left as-is",
			pattern: "/v1/thing/{id}",
			want:    "/v1/thing/{id}",
		},
		{
			name:    "multiple params in one pattern all collapse",
			pattern: fmt.Sprintf("/v1/group/{groupId:%s}/user/{userId:%s}/compare", hz_handler.RegexUuid, hz_handler.RegexUuid),
			want:    "/v1/group/{groupId}/user/{userId}/compare",
		},
		{
			name:    "mix of regex and plain params collapse correctly",
			pattern: fmt.Sprintf("/v1/snapshot/{userId:%s}/nearest/{timestamp}", hz_handler.RegexUuid),
			want:    "/v1/snapshot/{userId}/nearest/{timestamp}",
		},
		{
			name:    "empty pattern stays empty",
			pattern: "",
			want:    "",
		},
		{
			name:    "unbalanced opening brace falls back to a sane result without panicking",
			pattern: "/v1/group/{groupId:[0-9a-fA-F",
			want:    "/v1/group/{groupId}",
		},
		{
			name:    "unbalanced closing brace falls back to a sane result without panicking",
			pattern: "/health}",
			want:    "/health}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := cleanRoutePattern(tt.pattern); got != tt.want {
				t.Fatalf("cleanRoutePattern(%q) = %q, want %q", tt.pattern, got, tt.want)
			}
		})
	}
}

func TestCleanRoutePatternNeverHangsOrPanicsOnMalformedInput(t *testing.T) {
	malformed := []string{
		"{{{{{",
		"}}}}}",
		"{foo:bar",
		"{foo{bar}",
		"{foo:{bar}baz}",
		"{:}",
		"{{}}",
	}

	for _, pattern := range malformed {
		pattern := pattern
		t.Run(pattern, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("cleanRoutePattern(%q) panicked: %v", pattern, r)
				}
			}()
			_ = cleanRoutePattern(pattern)
		})
	}
}
