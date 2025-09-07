package converter

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/yuin/goldmark"
	highlight "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	ghtml "github.com/yuin/goldmark/renderer/html"
)

type Converter struct {
	md goldmark.Markdown
}

func New(unsafe bool) *Converter {
	md := goldmark.New(
		goldmark.WithExtensions(
			extension.GFM,
			extension.DefinitionList,
			extension.Footnote,
			highlight.NewHighlighting(
				highlight.WithStyle("github"),

				highlight.WithFormatOptions(
					html.WithLineNumbers(false),
					html.WithClasses(true),
				),
			),
		),

		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			ghtml.WithUnsafe(),
		),
	)
	return &Converter{md: md}
}

func (c *Converter) Convert(src []byte, standalone bool, title, cssHref, inPath string) ([]byte, error) {
	var body bytes.Buffer
	if err := c.md.Convert(src, &body); err != nil {
		return nil, err
	}

	if !standalone {
		return body.Bytes(), nil
	}

	docTitle := firstNonEmpty(title, deriveTitle(inPath))
	var cssTag string
	if strings.TrimSpace(cssHref) != "" {
		cssTag = fmt.Sprintf(`<link rel = "stylesheet" href="%s">`, cssHref)
	}

	wrapped := fmt.Sprintf(`<!doctype html>
		<html lang="en">
		<head>
		<meta charset="utf-8">
		<meta name="viewport" content="width=device-width, initial-scale=1">
		<title>%s</title>
		%s
		</head>
		<body>
		<main class="content">
		%s
		</main>
		</body>
		</html>
		`, htmlEscape(docTitle), cssTag, body.String())

	return []byte(wrapped), nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func deriveTitle(inpath string) string {
	if inpath == "" {
		return "Document"
	}

	base := filepath.Base(inpath)

	if i := strings.LastIndexByte(base, '.'); i > 0 {
		return base[:i]
	}
	return base
}

func htmlEscape(s string) string {
	replacer := strings.NewReplacer(
		`&`, "&amp;",
		`<`, "&lt;",
		`>`, "&gt;",
		`"`, "&quot;",
		`'`, "&#39",
	)
	return replacer.Replace(s)
}
