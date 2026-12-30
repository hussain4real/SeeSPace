package marketplace

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"html/template"
	"net/http"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/view"
	"go.laravel.com/vite"
	"go.laravel.com/web"
)

const (
	headerInertia  = "X-Inertia"
	headerVersion  = "X-Inertia-Version"
	headerLocation = "X-Inertia-Location"
	noStoreHeader  = "no-store, private"
)

var headEscape = strings.NewReplacer(
	"&", "&amp;",
	"<", "&lt;",
	">", "&gt;",
	`"`, "&quot;",
	"'", "&#039;",
).Replace

type pageMetadata struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Canonical   string `json:"canonical"`
}

type publicInertiaPage struct {
	Component string         `json:"component"`
	Props     map[string]any `json:"props"`
	URL       string         `json:"url"`
	Version   string         `json:"version"`
}

func renderPublicInertia(r *web.Request, status int, component, pageURL string, props map[string]any, meta *pageMetadata, noIndex bool) *web.Response {
	version, _ := vite.From(r).ManifestHash()
	visit := r.Header.Get(headerInertia) != ""
	if visit && r.Method == http.MethodGet && r.Header.Get(headerVersion) != version {
		return web.NoContent().
			WithStatus(http.StatusConflict).
			WithHeader(headerLocation, canonicalURL(r, pageURL)).
			WithHeader(headerVersion, version).
			WithHeader("Vary", headerInertia).
			WithHeader("Cache-Control", noStoreHeader)
	}

	if props == nil {
		props = map[string]any{}
	}
	payload := publicInertiaPage{
		Component: component,
		Props:     props,
		URL:       pageURL,
		Version:   version,
	}

	encoded, err := json.Marshal(payload, jsontext.EscapeForHTML(true))
	if err != nil {
		return web.Fail(err)
	}

	if visit {
		res := web.Text("").WithStatus(status)
		res.Body = encoded
		return res.
			WithHeader("Content-Type", "application/json").
			WithHeader(headerInertia, "true").
			WithHeader("Vary", headerInertia).
			WithHeader("Cache-Control", noStoreHeader)
	}

	headHTML := buildPublicHead(meta, noIndex)
	bodyHTML := `<script data-page="app" type="application/json">` + string(encoded) + `</script><div id="app"></div>`
	rendered, err := view.Render(r, "app", inertia.Root{
		Component: component,
		Props:     props,
		URL:       pageURL,
		Version:   version,
		Head:      template.HTML(headHTML),
		Body:      template.HTML(bodyHTML),
	})
	if err != nil {
		return web.Fail(err)
	}

	res := web.HTML("").WithStatus(status)
	res.Body = rendered
	return res.
		WithHeader("Vary", headerInertia).
		WithHeader("Cache-Control", noStoreHeader)
}

func renderPublicNotFound(r *web.Request) *web.Response {
	return renderPublicInertia(
		r,
		http.StatusNotFound,
		"marketplace/NotFound",
		"/listings/unavailable",
		map[string]any{},
		&pageMetadata{Title: "Listing unavailable · SeeSpace"},
		true,
	)
}

func renderPublicInvalidFilters(r *web.Request, filterErrors []string) *web.Response {
	if filterErrors == nil {
		filterErrors = []string{}
	}
	return renderPublicInertia(
		r,
		http.StatusUnprocessableEntity,
		"marketplace/InvalidFilters",
		"/listings",
		map[string]any{"filterErrors": filterErrors},
		&pageMetadata{Title: "Invalid search filters · SeeSpace"},
		true,
	)
}

func buildPublicHead(meta *pageMetadata, noIndex bool) string {
	var tags []string
	title := "SeeSpace"
	if meta != nil && meta.Title != "" {
		title = meta.Title
	}
	tags = append(tags, `<title data-inertia="">`+headEscape(title)+`</title>`)
	if noIndex {
		tags = append(tags, `<meta data-inertia="robots" name="robots" content="noindex">`)
	}
	if meta != nil && meta.Description != "" && meta.Canonical != "" {
		desc := headEscape(meta.Description)
		canon := headEscape(meta.Canonical)
		escapedTitle := headEscape(title)
		tags = append(tags,
			`<meta data-inertia="description" name="description" content="`+desc+`">`,
			`<link data-inertia="canonical" rel="canonical" href="`+canon+`">`,
			`<meta data-inertia="og:title" property="og:title" content="`+escapedTitle+`">`,
			`<meta data-inertia="og:description" property="og:description" content="`+desc+`">`,
			`<meta data-inertia="og:url" property="og:url" content="`+canon+`">`,
		)
	}

	return strings.Join(tags, "\n")
}

func canonicalURL(r *web.Request, path string) string {
	base := strings.TrimRight(config.From(r).App.URL, "/")
	if base == "" {
		base = strings.TrimRight(r.Root(), "/")
	}

	return base + path
}
