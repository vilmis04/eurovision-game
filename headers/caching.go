package headers

import (
	"strings"
	"time"

	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// Caching sets Cache-Control on the files in public, which Laravel serves without one, and keeps pages out of
// caches. It's global middleware because public files are served before routing, outside any route's middleware.
type Caching struct{}

func (Caching) Handle(r *web.Request, next web.Next) *web.Response {
	return selectCachePolicy(r.URL.Path).Handle(r, next)
}

const year = 365 * 24 * time.Hour

var (
	// Vite puts a content hash in every file name under build/assets, so a changed file gets a new URL.
	hashedAssetPolicy = middleware.CacheHeaders{Public: true, MaxAge: year, Immutable: true}
	// Flags and the favicon keep their names when they change, so browsers check back daily.
	unhashedFilePolicy = middleware.CacheHeaders{Public: true, MaxAge: 24 * time.Hour}
	// Pages, Inertia responses and redirects carry the visitor's data and session cookies.
	pagePolicy = middleware.CacheHeaders{Private: true, NoCache: true}
)

func selectCachePolicy(path string) middleware.CacheHeaders {
	if strings.HasPrefix(path, "/build/assets/") {
		return hashedAssetPolicy
	}
	if strings.HasPrefix(path, "/flags/") || path == "/favicon.ico" {
		return unhashedFilePolicy
	}

	return pagePolicy
}
