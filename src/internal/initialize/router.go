package initialize

import (
	"net/http"
	"regexp"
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

var routeRegexPattern = regexp.MustCompile(`\{(\w+):[^}]+\}`)

func chiRouteLabeler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		routePattern := chi.RouteContext(r.Context()).RoutePattern()
		if routePattern != "" {
			cleanRoute := routeRegexPattern.ReplaceAllString(routePattern, "{$1}")
			labeler, _ := otelhttp.LabelerFromContext(r.Context())
			labeler.Add(attribute.String("http.route", cleanRoute))
		}
	})
}
