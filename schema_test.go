// Checks the schemas against the example workspace and the cases in testdata/. Run: go test ./...
package schema

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"go.yaml.in/yaml/v3"
)

const base = "https://schemas.getaidas.dev/workspace/v1/"

// load resolves the schema named file (e.g. "request.schema.json"), serving the other schemas from v1/.
func load(t *testing.T, file string) *jsonschema.Resolved {
	t.Helper()
	read := func(name string) (*jsonschema.Schema, error) {
		data, err := os.ReadFile(filepath.Join("v1", name))
		if err != nil {
			return nil, err
		}
		var s jsonschema.Schema
		return &s, json.Unmarshal(data, &s)
	}
	root, err := read(file)
	if err != nil {
		t.Fatal(err)
	}
	rs, err := root.Resolve(&jsonschema.ResolveOptions{
		BaseURI: base + file,
		Loader: func(u *url.URL) (*jsonschema.Schema, error) {
			if !strings.HasPrefix(u.String(), base) {
				return nil, fmt.Errorf("%s is outside this repository", u)
			}
			return read(path.Base(u.Path))
		},
	})
	if err != nil {
		t.Fatalf("%s: %v", file, err)
	}
	return rs
}

// instance reads a YAML file as the JSON value a schema validates.
func instance(t *testing.T, p string) any {
	t.Helper()
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var v any
	if err := yaml.Unmarshal(data, &v); err != nil {
		t.Fatalf("%s: %v", p, err)
	}
	j, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("%s: %v", p, err)
	}
	var out any
	json.Unmarshal(j, &out)
	return out
}

// schemaFor picks the schema for a file inside a workspace, as an editor mapping would.
func schemaFor(rel string) string {
	switch {
	case rel == ".aidas/aidas.yaml":
		return "workspace.schema.json"
	case strings.HasPrefix(rel, ".aidas/environments/"):
		return "environment.schema.json"
	case strings.HasPrefix(rel, ".aidas/listeners/"):
		return "listener.schema.json"
	case strings.HasPrefix(rel, ".aidas/mocks/"):
		return "mock.schema.json"
	case strings.HasPrefix(rel, ".aidas/workflows/"):
		return "workflow.schema.json"
	case strings.HasPrefix(rel, ".aidas/collections/"):
		return "collection-file.schema.json"
	}
	return ""
}

func TestExampleWorkspace(t *testing.T) {
	schemas := map[string]*jsonschema.Resolved{}
	n := 0
	err := filepath.WalkDir("examples", func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".yaml" {
			return err
		}
		i := strings.Index(filepath.ToSlash(p), "/.aidas/")
		name := schemaFor(filepath.ToSlash(p)[i+1:])
		if name == "" {
			t.Errorf("%s: no schema for this path", p)
			return nil
		}
		if schemas[name] == nil {
			schemas[name] = load(t, name)
		}
		if err := schemas[name].Validate(instance(t, p)); err != nil {
			t.Errorf("%s: %v", p, err)
		}
		n++
		return nil
	})
	if err != nil || n < 10 {
		t.Fatalf("checked %d files: %v", n, err)
	}
}

// testdata/valid and testdata/invalid hold <schema>-<case>.yaml files.
func TestCases(t *testing.T) {
	for _, dir := range []string{"valid", "invalid"} {
		files, _ := filepath.Glob(filepath.Join("testdata", dir, "*.yaml"))
		if len(files) == 0 {
			t.Fatalf("no cases in testdata/%s", dir)
		}
		for _, f := range files {
			kind, _, _ := strings.Cut(filepath.Base(f), "-")
			t.Run(dir+"/"+filepath.Base(f), func(t *testing.T) {
				err := load(t, kind+".schema.json").Validate(instance(t, f))
				if dir == "valid" && err != nil {
					t.Error(err)
				}
				if dir == "invalid" && err == nil {
					t.Error("accepted")
				}
			})
		}
	}
}

// The dispatcher sends a file with request: to the request schema and others to the collection one.
func TestCollectionFile(t *testing.T) {
	rs := load(t, "collection-file.schema.json")
	for _, f := range []string{"testdata/invalid/request-no-url.yaml", "testdata/invalid/collection-duplicate-order.yaml"} {
		if rs.Validate(instance(t, f)) == nil {
			t.Errorf("%s accepted", f)
		}
	}
	for _, f := range []string{"testdata/valid/request-every-field.yaml", "testdata/valid/collection-auth-basic.yaml"} {
		if err := rs.Validate(instance(t, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
}
