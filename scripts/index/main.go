// Command index writes the index page of schemas.getaidas.dev from the schemas in v1/.
//
//	go run ./scripts/index v1 public/index.html
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Schema is what the page shows of one schema file.
type Schema struct {
	File        string
	ID          string `json:"$id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Match       string // the workspace files it is for; "" for shared definitions
}

// order and matches: the schemas in reading order, and the files each is for (as in the README).
var order = []string{"workspace", "environment", "listener", "mock", "workflow", "collection-file", "request", "collection", "common"}
var matches = map[string]string{
	"workspace":       ".aidas/aidas.yaml",
	"environment":     ".aidas/environments/*.yaml",
	"listener":        ".aidas/listeners/*.yaml",
	"mock":            ".aidas/mocks/*.yaml",
	"workflow":        ".aidas/workflows/*.yaml",
	"collection-file": ".aidas/collections/**/*.yaml",
	"request":         "request files under .aidas/collections/",
	"collection":      "collection.yaml and folder.yaml",
}

func load(dir string) ([]Schema, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.schema.json"))
	if err != nil {
		return nil, err
	}
	var out []Schema
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		var s Schema
		if err := json.Unmarshal(data, &s); err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		s.File = filepath.Base(f)
		name := s.File[:len(s.File)-len(".schema.json")]
		if !slices.Contains(order, name) || s.ID == "" || s.Title == "" {
			return nil, fmt.Errorf("%s: unknown schema, or no $id or title", f)
		}
		s.Match = matches[name]
		s.Title, _, _ = strings.Cut(s.Title, " (") // the files it is for are shown beside it
		out = append(out, s)
	}
	slices.SortFunc(out, func(a, b Schema) int {
		return slices.Index(order, a.File[:len(a.File)-12]) - slices.Index(order, b.File[:len(b.File)-12])
	})
	if len(out) != len(order) {
		return nil, fmt.Errorf("found %d schemas in %s, want %d", len(out), dir, len(order))
	}
	return out, nil
}

// render returns the page for schemas, which must be in the order load returns them.
func render(schemas []Schema) ([]byte, error) {
	byName := map[string]string{}
	for _, s := range schemas {
		byName[s.File] = s.ID
	}
	var b bytes.Buffer
	err := page.Execute(&b, map[string]any{"Schemas": schemas, "URL": byName})
	return b.Bytes(), err
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: index <schema dir> <output file>")
		os.Exit(2)
	}
	schemas, err := load(os.Args[1])
	if err == nil {
		var html []byte
		if html, err = render(schemas); err == nil {
			err = os.WriteFile(os.Args[2], html, 0o644)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "index:", err)
		os.Exit(1)
	}
}

var page = template.Must(template.New("index").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Aidas workspace schemas</title>
<meta name="description" content="JSON Schemas for the YAML files of an Aidas workspace: editor completion and checks, and validation in CI.">
<link rel="stylesheet" href="/style.css">
</head>
<body>
<header class="top">
  <div class="shell bar">
    <a class="brand" href="https://getaidas.dev" aria-label="Aidas home"><span class="mark" aria-hidden="true"><i></i><i></i><i></i></span><span>aidas</span></a>
    <span class="crumb">schemas</span>
    <nav aria-label="Links"><a href="https://github.com/getaidas/workspace-schema">GitHub</a><a href="https://docs.getaidas.dev/">Docs</a></nav>
  </div>
</header>
<main class="shell">
  <p class="eyebrow">JSON Schema draft 2020-12 · version 1 (draft)</p>
  <h1>Workspace schemas</h1>
  <p class="lead">JSON Schemas for the YAML files in an Aidas workspace's <code>.aidas/</code> folder. Use them for completion and checks in your editor, or to validate workspace files in CI.</p>
  <p class="note">Version 1 is a draft: the format may still change before Aidas's first release.</p>

  <h2 id="schemas">Schemas</h2>
  <ul class="list">
  {{- range .Schemas}}
    <li>
      <div class="head"><a class="file" href="{{.ID}}">{{.File}}</a>{{if .Match}}<span class="for">{{.Match}}</span>{{else}}<span class="for">shared definitions</span>{{end}}</div>
      <p class="title">{{.Title}}</p>
      {{- if .Description}}<p class="desc">{{.Description}}</p>{{end}}
      <code class="url">{{.ID}}</code>
    </li>
  {{- end}}
  </ul>

  <h2 id="editor">In your editor</h2>
  <p>With the YAML extension (Red Hat) in VS Code, add this to <code>.vscode/settings.json</code>:</p>
<pre><code>{
  "yaml.schemas": {
    "{{index .URL "workspace.schema.json"}}": ".aidas/aidas.yaml",
    "{{index .URL "environment.schema.json"}}": ".aidas/environments/*.yaml",
    "{{index .URL "listener.schema.json"}}": ".aidas/listeners/*.yaml",
    "{{index .URL "mock.schema.json"}}": ".aidas/mocks/*.yaml",
    "{{index .URL "workflow.schema.json"}}": ".aidas/workflows/*.yaml",
    "{{index .URL "collection-file.schema.json"}}": ".aidas/collections/**/*.yaml"
  }
}</code></pre>
  <p>Or name the schema in a comment at the top of one file. Aidas keeps comments when it saves.</p>
<pre><code># yaml-language-server: $schema={{index .URL "request.schema.json"}}</code></pre>
  <p>Rules, limits and tests are in the <a href="https://github.com/getaidas/workspace-schema#readme">repository's README</a>.</p>
</main>
<footer class="shell foot">
  <span>Apache License 2.0</span>
  <a href="https://github.com/getaidas/workspace-schema">Source on GitHub</a>
  <a href="https://getaidas.dev">getaidas.dev</a>
</footer>
</body>
</html>
`))
