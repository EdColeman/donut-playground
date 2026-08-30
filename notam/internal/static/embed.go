package static

// Public contains all static assets (CSS, future JS) via go:embed.
// In Lambda builds the embed directive is active; during dev the static middleware serves from disk.
var Public = "embedded-static"