package services

import (
	"context"
	"errors"
	"net/url"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Analytics             Analytics
	ContentSecurityPolicy ContentSecurityPolicy
}

// Analytics mirrors the build variables the frontend bundle was compiled with, so the server's Content Security
// Policy allows the PostHog host the bundle calls. The Dockerfile copies them into the runtime image.
type Analytics struct {
	IsEnabled bool
	// Origin is the PostHog host's scheme and host, without the path a reverse proxy may add.
	Origin string
}

type ContentSecurityPolicy struct {
	// IsEnforced switches the policy from Content-Security-Policy-Report-Only to Content-Security-Policy.
	IsEnforced bool
}

// defaultPostHogHost matches DEFAULT_POSTHOG_HOST in resources/js/analytics.ts.
const defaultPostHogHost = "https://eu.i.posthog.com"

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Analytics: Analytics{
			IsEnabled: env.String("VITE_POSTHOG_KEY", "") != "",
			Origin:    env.Value("VITE_POSTHOG_HOST", defaultPostHogHost, parseOrigin),
		},
		ContentSecurityPolicy: ContentSecurityPolicy{
			IsEnforced: env.Bool("CSP_ENFORCE", false),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

func parseOrigin(value string) (string, error) {
	parsed, err := url.Parse(value)
	if err != nil || parsed.Host == "" || parsed.Scheme != "https" && parsed.Scheme != "http" {
		return "", errors.New("isn't an absolute http or https URL")
	}

	return parsed.Scheme + "://" + parsed.Host, nil
}
