package main

import (
	"strings"
	"testing"
)

func TestIndexListsEverySchema(t *testing.T) {
	schemas, err := load("../../v1")
	if err != nil {
		t.Fatal(err)
	}
	html, err := render(schemas)
	if err != nil {
		t.Fatal(err)
	}
	page := string(html)
	last := -1
	for _, s := range schemas {
		i := strings.Index(page, `href="`+s.ID+`"`)
		if i < 0 || i < last {
			t.Errorf("%s: missing, or out of order", s.ID)
		}
		last = i
	}
	for _, want := range []string{`"https://schemas.getaidas.dev/workspace/v1/environment.schema.json": ".aidas/environments/*.yaml"`, `"https://schemas.getaidas.dev/workspace/v1/workflow.schema.json": ".aidas/workflows/*.yaml"`, "$schema=https://schemas.getaidas.dev/workspace/v1/request.schema.json", "shared definitions"} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	if strings.Contains(page, "{{") {
		t.Error("unrendered template")
	}
}
