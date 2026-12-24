package initialize

import (
	"net/http"
	"strings"
	"time"

	"github.com/ctfloyd/hazelmere-commons/pkg/hz_logger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/attribute"
)

func InitRouter(log hz_logger.Logger) *chi.Mux {
	router := chi.NewRouter()
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(10 * time.Second))
	router.Use(middleware.RequestID)
	router.Use(func(next http.Handler) http.Handler {
		return otelhttp.NewMiddleware("hazelmere-worker")(next)
	})
	router.Use(chiRouteLabeler)
	router.Use(hz_logger.NewMiddleware(log).Serve)
	return router
}

// chiRouteLabeler adds the chi route pattern to otelhttp metrics/spans
func chiRouteLabeler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		routePattern := chi.RouteContext(r.Context()).RoutePattern()
		if routePattern != "" {
			cleanRoute := cleanRoutePattern(routePattern)
			labeler, _ := otelhttp.LabelerFromContext(r.Context())
			labeler.Add(attribute.String("http.route", cleanRoute))
		}
	})
}

// cleanRoutePattern strips the inline regex constraint from a chi route
// pattern's path params, leaving only "{paramName}".
//
// A naive single-regex replace (matching up to the first "}") breaks down
// because some param regexes - notably uuid patterns built from quantifiers
// like {8}, {4}, {12} - contain closing braces of their own, so the match
// stops early and leaves regex fragments (plus a stray brace) in the
// cleaned route. Scanning with brace-depth tracking handles arbitrarily
// nested braces inside the regex body correctly.
//
// For example:
//
//	{groupId:[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-...-{12}}  ->  {groupId}
//
// The scan never recurses and always makes forward progress one byte at a
// time, so malformed or unbalanced braces cannot cause a panic or a hang -
// at worst they produce a best-effort approximation of the input.
func cleanRoutePattern(pattern string) string {
	var sb strings.Builder
	sb.Grow(len(pattern))

	depth := 0      // how many nested "{" we're inside of
	inParam := true // only meaningful while depth > 0; true until the ":" is seen
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch c {
		case '{':
			depth++
			if depth == 1 {
				inParam = true
				sb.WriteByte(c)
			}
			// depth > 1 means we're inside the regex body (e.g. a {8}
			// quantifier) - drop it, it's part of the discarded regex.
		case '}':
			if depth == 0 {
				// Unbalanced closing brace with no opener; copy it through
				// rather than panicking on an index that doesn't exist.
				sb.WriteByte(c)
				continue
			}
			depth--
			if depth == 0 {
				sb.WriteByte('}')
			}
		case ':':
			if depth == 1 && inParam {
				// First colon at the top level of this param: everything
				// from here to the matching "}" is the regex body.
				inParam = false
				continue
			}
			if depth == 0 {
				sb.WriteByte(c)
			}
			// Otherwise we're inside the regex body already - discard.
		default:
			if depth == 0 {
				sb.WriteByte(c)
			} else if depth == 1 && inParam {
				// Part of the param name, e.g. "groupId".
				sb.WriteByte(c)
			}
			// Otherwise it's part of the discarded regex body.
		}
	}

	// Unbalanced: pattern ended while still inside a param (e.g. a missing
	// closing brace). Close it off so the label still looks like a path
	// template instead of a dangling fragment.
	if depth > 0 {
		sb.WriteByte('}')
	}

	return sb.String()
}
