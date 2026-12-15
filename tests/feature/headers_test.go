package feature_test

import (
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

const policyWithoutAnalytics = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:; font-src 'self'; connect-src 'self'; worker-src 'self'; object-src 'none'; " +
	"base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

func TestPagesSendTheSecurityHeadersAndAReportOnlyPolicy(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"VITE_POSTHOG_KEY": ""}))

	client.Get("/login").
		AssertOK().
		AssertHeader("X-Frame-Options", "DENY").
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		AssertHeader("Permissions-Policy", "camera=(), microphone=(), geolocation=()").
		AssertHeader("Content-Security-Policy-Report-Only", policyWithoutAnalytics).
		AssertHeaderMissing("Content-Security-Policy").
		AssertHeaderMissing("Strict-Transport-Security")
}

func TestThePolicyIsEnforcedWhenConfigured(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"VITE_POSTHOG_KEY": "", "CSP_ENFORCE": "true"}))

	client.Get("/login").
		AssertHeader("Content-Security-Policy", policyWithoutAnalytics).
		AssertHeaderMissing("Content-Security-Policy-Report-Only")
}

func TestLocalDevelopmentGetsNoPolicyForVitesDevServer(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": "local"}))

	client.WithHeader("X-Forwarded-Proto", "https").Get("/login").
		AssertHeader("X-Frame-Options", "DENY").
		AssertHeader("Referrer-Policy", "strict-origin-when-cross-origin").
		AssertHeaderMissing("Content-Security-Policy-Report-Only").
		AssertHeaderMissing("Content-Security-Policy").
		AssertHeaderMissing("Strict-Transport-Security")
}

func TestThePolicyAllowsPostHogCloudAndItsAssetsHostWhenAnalyticsAreOn(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"VITE_POSTHOG_KEY": "phc_test", "VITE_POSTHOG_HOST": ""}))

	client.Get("/login").
		AssertHeaderContains("Content-Security-Policy-Report-Only",
			"script-src 'self' https://eu.i.posthog.com https://eu-assets.i.posthog.com;").
		AssertHeaderContains("Content-Security-Policy-Report-Only",
			"connect-src 'self' https://eu.i.posthog.com https://eu-assets.i.posthog.com;").
		AssertHeaderContains("Content-Security-Policy-Report-Only", "worker-src 'self' blob:;")
}

func TestThePolicyAllowsTheOriginOfAProxiedPostHogHost(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"VITE_POSTHOG_KEY":  "phc_test",
		"VITE_POSTHOG_HOST": "https://analytics.example.com/ingest/",
	}))

	client.Get("/login").
		AssertHeaderContains("Content-Security-Policy-Report-Only", "script-src 'self' https://analytics.example.com;").
		AssertHeaderContains("Content-Security-Policy-Report-Only", "connect-src 'self' https://analytics.example.com;")
}

func TestHTTPSRequestsThroughTheProxyGetStrictTransportSecurity(t *testing.T) {
	client := tests.New(t)

	client.WithHeader("X-Forwarded-Proto", "https").Get("/login").
		AssertHeader("Strict-Transport-Security", "max-age=31536000")
}

func TestPagesAreNeverStoredByCaches(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertHeader("Cache-Control", "private, no-cache")
}

func TestFlagsAndTheFaviconAreCachedForADay(t *testing.T) {
	client := tests.New(t)

	client.Get("/flags/lt.svg").
		AssertOK().
		AssertHeader("Cache-Control", "public, max-age=86400").
		AssertHeader("X-Frame-Options", "DENY")
	client.Get("/favicon.ico").AssertOK().AssertHeader("Cache-Control", "public, max-age=86400")
}

func TestHashedBuildAssetsAreCachedForAYear(t *testing.T) {
	basePath := t.TempDir()
	assets := filepath.Join(basePath, "public", "build", "assets")
	if err := os.MkdirAll(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assets, "app-4f2a.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_BASE_PATH": basePath}))

	client.Get("/build/assets/app-4f2a.js").
		AssertOK().
		AssertHeader("Cache-Control", "public, max-age=31536000, immutable")
	client.Get("/build/assets/missing-0000.js").AssertNotFound().AssertHeaderMissing("Cache-Control")
}
