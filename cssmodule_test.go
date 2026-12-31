package middlewares

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	gothicComponents "github.com/gothicframework/components"
	"github.com/gothicframework/core/config"
)

func TestMiddlewareInjectsCSSModuleTracker(t *testing.T) {
	gothicComponents.SetCSSModuleManifest(map[string]string{
		"components/badge.css": "/public/css/components/badge.css?v=abc",
	})
	defer gothicComponents.SetCSSModuleManifest(nil)

	var first, second bytes.Buffer
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := gothicComponents.CSSModule("components/badge.css").Render(r.Context(), &first); err != nil {
			t.Errorf("first render: %v", err)
		}
		if err := gothicComponents.CSSModule("components/badge.css").Render(r.Context(), &second); err != nil {
			t.Errorf("second render: %v", err)
		}
	})

	h := Middleware(config.RuntimeConfig{})(next)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if got := strings.Count(first.String(), "<link"); got != 1 {
		t.Errorf("first render should emit one link, got %q", first.String())
	}
	if second.Len() != 0 {
		t.Errorf("duplicate module in the same request should render nothing, got %q", second.String())
	}
}
