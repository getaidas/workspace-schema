# Aidas workspace schema

JSON Schemas for the files of an [Aidas](https://getaidas.dev) workspace: the YAML files under `.aidas/` that hold requests, collections and environments. Use them to validate workspace files in CI, or to get completion and checks in your editor.

**Status: version 1, draft.** The schemas describe what Aidas reads today. The format is not frozen yet and may change before Aidas's first release.

## Files

| File in a workspace | Schema |
|---|---|
| `.aidas/aidas.yaml` | [`v1/workspace.schema.json`](v1/workspace.schema.json) |
| `.aidas/environments/*.yaml` | [`v1/environment.schema.json`](v1/environment.schema.json) |
| `.aidas/collections/**/collection.yaml`, `folder.yaml` | [`v1/collection.schema.json`](v1/collection.schema.json) |
| `.aidas/collections/**/*.yaml` (any other file) | [`v1/request.schema.json`](v1/request.schema.json) |
| Any file under `.aidas/collections/` | [`v1/collection-file.schema.json`](v1/collection-file.schema.json): a file with a `request:` key is checked as a request, any other as a collection or folder |

[`v1/common.schema.json`](v1/common.schema.json) holds the shared definitions: IDs, names, variables and auth. `.aidas/local/` is private to each machine and has no schema.

The schemas use JSON Schema draft 2020-12. Their `$id`s are under `https://getaidas.dev/schemas/workspace/v1/`, and they refer to each other by relative path.

[`examples/nexus/`](examples/nexus/.aidas) is a complete, fictional workspace.

## In your editor

With the YAML extension (Red Hat) in VS Code, add this to `.vscode/settings.json`:

```json
{
  "yaml.schemas": {
    "https://getaidas.dev/schemas/workspace/v1/workspace.schema.json": ".aidas/aidas.yaml",
    "https://getaidas.dev/schemas/workspace/v1/environment.schema.json": ".aidas/environments/*.yaml",
    "https://getaidas.dev/schemas/workspace/v1/collection-file.schema.json": ".aidas/collections/**/*.yaml"
  }
}
```

Until those URLs are served, use paths to a local copy of `v1/` instead.

Or put a comment at the top of a single file:

```yaml
# yaml-language-server: $schema=https://getaidas.dev/schemas/workspace/v1/request.schema.json
```

Aidas keeps comments when it saves a file.

## Rules worth knowing

- **Every file** has `version: 1`, an `id` and a `name`. IDs are 2–64 lowercase letters, digits, `_` or `-`, start with a letter, and are unique across the workspace. They never change when a file is renamed or moved.
- **Unknown keys are refused, except `x-` keys.** Put your own data under keys that start with `x-` (for example `x-owner: payments-team`); Aidas keeps them when it saves the file. This applies at the top level of each file, under a request's `settings:` and under each declared secret.
- **No secret values in files.** Use `{{secret:name}}` references in requests, and declare the names under an environment's `secrets:`. The values live in each person's OS keychain, or in environment variables in CI. The schema refuses a value written next to a secret's name, but it can't tell whether a literal `token:` or `password:` is a real credential.
- **Text values** may be written as YAML numbers or booleans (`value: 3`). Aidas reads them as text.

## What the schema doesn't check

Aidas checks these when it opens the workspace (`aidas check` reports them); JSON Schema can't express them:

- IDs unique across files, and `order:` entries that exist in that folder.
- The JSONPath of assertions and extractions beyond its leading `$`: Aidas supports `$`, `.key`, `[index]` and `['key']`.
- HMAC templates: only `{timestamp}`, `{method}`, `{path}`, `{query}`, `{body}` and `{body_sha256}` are placeholders.
- A timeout between 1 ms and 1 hour (the schema checks only the duration syntax, e.g. `500ms`, `30s`).
- Each extracted variable named only once per request.
- Files over 1 MiB.

## Where the schema is stricter than Aidas

Aidas loads some files the schema refuses, so that a file written by a newer or older version, or edited by hand, still opens:

| The schema refuses | Aidas today |
|---|---|
| Unknown keys without an `x-` prefix | Keeps them and ignores them |
| An auth type it doesn't support, such as `oauth2` | Loads the file and warns; the requests get no auth from it |
| Fields of another auth type (a `username` on `bearer`) | Ignores them |
| An ID repeated in `order:` | Warns |
| A value next to a declared secret's name | Ignores the value and warns |

## Tests

```bash
go test ./...
```

`schema_test.go` validates the example workspace and every file in `testdata/`: everything in `testdata/valid/` must pass and everything in `testdata/invalid/` must fail. File names start with the schema they're checked against (`request-…`, `environment-…`).

## Versioning

The major version is part of every `$id` (`/v1/`) and matches `version:` in the files. A change that refuses files the previous schema accepted needs a new major version, along with a migration in Aidas.

## Licence

[Apache License 2.0](LICENSE).
