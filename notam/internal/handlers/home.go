package handlers

import (
	"net/http"

	"notam/internal/templates"

	"github.com/a-h/templ"
	"github.com/labstack/echo/v4"
)

func Home(c echo.Context) error {
	return Render(c, templates.Home())
}

func Hello(c echo.Context) error {
	return Render(c, templ.Raw(`<div class="p-4 bg-emerald-950 border border-emerald-500 rounded-xl">
		<strong>Hello from AWS Lambda + HTMX!</strong><br>
		<span class="text-emerald-400">Server time: `+http.TimeFormat+`</span>
	</div>`))
}

func SampleNotam(c echo.Context) error {
	// In a real app this would parse files from data/ or query a DB
	content := `<div class="p-6 bg-zinc-950 border border-amber-500 rounded-xl">
		<h3 class="font-semibold text-amber-400 mb-3">Sample NOTAM • 03-165</h3>
		<pre class="text-xs text-zinc-400 overflow-auto">A1234/25 NOTAMN
Q) EGTT/QMRXX/IV/NBO/A/000/999/5129N00028W005
A) EGLL
B) 2508161200 C) 2508161800
E) RUNWAY 09R/27L CLSD FOR MAINTENANCE.</pre>
		<div class="mt-4 text-[10px] text-zinc-500">Loaded from embedded data or real source</div>
	</div>`

	return Render(c, templ.Raw(content))
}

// Render is a helper to render templ components with proper headers
func Render(c echo.Context, component templ.Component) error {
	c.Response().Header().Set("Content-Type", "text/html; charset=utf-8")
	return component.Render(c.Request().Context(), c.Response().Writer)
}