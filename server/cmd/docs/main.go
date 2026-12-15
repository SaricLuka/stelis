// Command docs generates the GitHub Pages site from the repository root.
package main

import (
	"bytes"
	"encoding/json"
	"html/template"
	"log"
	"os"

	"github.com/SaricLuka/stelis/server"
	"github.com/SaricLuka/stelis/server/internal/httpserver"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

func main() {
	if err := generate(); err != nil {
		log.Fatal(err)
	}
}

func generate() error {
	version := server.Version()
	schema, err := json.Marshal(httpserver.OpenAPI(version))
	if err != nil {
		return err
	}
	source, err := os.ReadFile("docs/frontend.md")
	if err != nil {
		return err
	}
	md := goldmark.New(goldmark.WithExtensions(extension.Table), goldmark.WithParserOptions(parser.WithAutoHeadingID()))
	var guide bytes.Buffer
	if err := md.Convert(source, &guide); err != nil {
		return err
	}
	if err := os.MkdirAll("dist/docs/downloads", 0755); err != nil {
		return err
	}
	if err := os.WriteFile("dist/docs/openapi.json", schema, 0644); err != nil {
		return err
	}
	// Goldmark renders the checked-in guide with raw HTML disabled.
	data := struct {
		Version string
		Guide   template.HTML
	}{version, template.HTML(guide.String())}

	if err := render("docs/index.html", "dist/docs/index.html", data); err != nil {
		return err
	}
	return render("docs/downloads.html", "dist/docs/downloads/index.html", data)
}

func render(source, destination string, data any) error {
	page, err := template.ParseFiles(source)
	if err != nil {
		return err
	}
	var html bytes.Buffer
	if err := page.Execute(&html, data); err != nil {
		return err
	}
	return os.WriteFile(destination, html.Bytes(), 0644)
}
