package headers

import (
	"regexp"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/services"
)

// Security adds the headers the old client's nginx sent and Laravel's SecurityHeaders doesn't. It's appended to the
// global middleware, inside SecurityHeaders, which keeps the X-Frame-Options value set here.
type Security struct{}

func (Security) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)

	setIfMissing(res, "X-Frame-Options", "DENY")
	setIfMissing(res, "Referrer-Policy", "strict-origin-when-cross-origin")
	setIfMissing(res, "Permissions-Policy", "camera=(), microphone=(), geolocation=()")

	// Vite's dev server serves scripts and a websocket from another origin, so local development gets no policy.
	if config.From(r).App.Env == config.Local {
		return res
	}

	setIfMissing(res, contentSecurityPolicyHeader(r), buildContentSecurityPolicy(services.From(r).Analytics))
	if r.IsSecure() {
		setIfMissing(res, "Strict-Transport-Security", "max-age=31536000")
	}

	return res
}

// postHogCloudRegionHostRegex matches PostHog Cloud's ingestion hosts, whose scripts load from a separate assets host:
// "https://eu.i.posthog.com" and "https://us.i.posthog.com" match; "https://analytics.example.com" doesn't.
var postHogCloudRegionHostRegex = regexp.MustCompile(`^https://(eu|us)\.i\.posthog\.com$`)

// buildContentSecurityPolicy starts from the old client's policy. Fonts and the normalize stylesheet are bundled now,
// so Google Fonts and cdnjs are gone. Emotion injects <style> tags at runtime, hence 'unsafe-inline' for styles only.
func buildContentSecurityPolicy(analytics services.Analytics) string {
	scriptSources := []string{"'self'"}
	connectSources := []string{"'self'"}
	workerSources := []string{"'self'"}
	if analytics.IsEnabled {
		postHogSources := listPostHogSources(analytics.Origin)
		scriptSources = append(scriptSources, postHogSources...)
		connectSources = append(connectSources, postHogSources...)
		// PostHog's session recorder compresses in a worker built from a blob.
		workerSources = append(workerSources, "blob:")
	}

	directives := []string{
		"default-src 'self'",
		"script-src " + strings.Join(scriptSources, " "),
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data:",
		"font-src 'self'",
		"connect-src " + strings.Join(connectSources, " "),
		"worker-src " + strings.Join(workerSources, " "),
		"object-src 'none'",
		"base-uri 'self'",
		"form-action 'self'",
		"frame-ancestors 'none'",
	}

	return strings.Join(directives, "; ")
}

func listPostHogSources(origin string) []string {
	region := postHogCloudRegionHostRegex.FindStringSubmatch(origin)
	if region == nil {
		return []string{origin}
	}

	return []string{origin, "https://" + region[1] + "-assets.i.posthog.com"}
}

func contentSecurityPolicyHeader(r *web.Request) string {
	if services.From(r).ContentSecurityPolicy.IsEnforced {
		return "Content-Security-Policy"
	}

	return "Content-Security-Policy-Report-Only"
}

func setIfMissing(res *web.Response, name, value string) {
	if res.Header.Get(name) == "" {
		res.Header.Set(name, value)
	}
}
