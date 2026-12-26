# Aidas workspace schema

JSON Schemas for the files of an [Aidas](https://getaidas.dev) workspace: the YAML files under `.aidas/` that hold requests, collections, environments, listeners, mocks and workflows. Use them to validate workspace files in CI, or to get completion and checks in your editor.

**Status: version 1, draft.** The schemas describe what Aidas reads today. The format is not frozen yet and may change before Aidas's first release.

## Files

| File in a workspace | Schema |
|---|---|
| `.aidas/aidas.yaml` | [`v1/workspace.schema.json`](v1/workspace.schema.json) |
| `.aidas/environments/*.yaml` | [`v1/environment.schema.json`](v1/environment.schema.json) |
| `.aidas/listeners/*.yaml` | [`v1/listener.schema.json`](v1/listener.schema.json) |
| `.aidas/mocks/*.yaml` | [`v1/mock.schema.json`](v1/mock.schema.json) |
| `.aidas/workflows/*.yaml` | [`v1/workflow.schema.json`](v1/workflow.schema.json) |
| `.aidas/collections/**/collection.yaml`, `folder.yaml` | [`v1/collection.schema.json`](v1/collection.schema.json) |
| `.aidas/collections/**/*.yaml` (any other file) | [`v1/request.schema.json`](v1/request.schema.json) |
| Any file under `.aidas/collections/` | [`v1/collection-file.schema.json`](v1/collection-file.schema.json): a file with a `request:` key is checked as a request, any other as a collection or folder |

[`v1/common.schema.json`](v1/common.schema.json) holds the shared definitions: IDs, names, variables and auth. `.aidas/local/` is private to each machine and has no schema.

The schemas use JSON Schema draft 2020-12. Each is served at its `$id`, under `https://schemas.getaidas.dev/workspace/v1/` (for example [`request.schema.json`](https://schemas.getaidas.dev/workspace/v1/request.schema.json)), and they refer to each other by relative path.

[`examples/nexus/`](examples/nexus/.aidas) is a complete, fictional workspace.

## In your editor

With the YAML extension (Red Hat) in VS Code, add this to `.vscode/settings.json`:

```json
{
  "yaml.schemas": {
    "https://schemas.getaidas.dev/workspace/v1/workspace.schema.json": ".aidas/aidas.yaml",
    "https://schemas.getaidas.dev/workspace/v1/environment.schema.json": ".aidas/environments/*.yaml",
    "https://schemas.getaidas.dev/workspace/v1/listener.schema.json": ".aidas/listeners/*.yaml",
    "https://schemas.getaidas.dev/workspace/v1/mock.schema.json": ".aidas/mocks/*.yaml",
    "https://schemas.getaidas.dev/workspace/v1/workflow.schema.json": ".aidas/workflows/*.yaml",
    "https://schemas.getaidas.dev/workspace/v1/collection-file.schema.json": ".aidas/collections/**/*.yaml"
  }
}
```

Or put these comments at the top of a single request file for GoLand and the YAML language server:

```yaml
# $schema: https://schemas.getaidas.dev/workspace/v1/request.schema.json
# yaml-language-server: $schema=https://schemas.getaidas.dev/workspace/v1/request.schema.json
```

Aidas adds schema comments for both GoLand and the YAML language server when it creates workspace files, and keeps comments when it saves a file. Copies retain existing schema associations.

## Rules worth knowing

- **Every file** has `version: 1`, an `id` and a `name`. IDs are 2–64 lowercase letters, digits, `_` or `-`, start with a letter, and are unique across the workspace. They never change when a file is renamed or moved.
- **Unknown keys are refused, except `x-` keys.** Put your own data under keys that start with `x-` (for example `x-owner: payments-team`); Aidas keeps them when it saves the file. This applies at the top level of each file, under a request's `settings:` and under each declared secret.
- **No secret values in files.** Use `{{secret:name}}` references in requests, and declare the names under an environment's `secrets:`, or under `secrets:` in `aidas.yaml` for every environment (an environment's declaration of the same name wins). The values live in each person's OS keychain, or in environment variables in CI. The schema refuses a value written next to a secret's name, but it can't tell whether a literal `token:` or `password:` is a real credential.
- **A `graphql` body** holds the query in `content` and, optionally, `variables` and `operation_name`. `variables` is JSON text, not YAML, so a `{{reference}}` in it may be unquoted; neither the schema nor opening the file checks that it is JSON, but Aidas refuses to send variables that aren't one JSON object. The body takes no `form` or `file`.
- **Text values** may be written as YAML numbers or booleans (`value: 3`). Aidas reads them as text. A `graphql` body's `variables` and `operation_name` may also have no value, which means empty.

## What the schema doesn't check

Aidas checks these when it opens the workspace (`aidas check` reports them); JSON Schema can't express them:

- IDs unique across files, and `order:` entries that exist in that folder.
- The JSONPath of assertions and extractions beyond its leading `$`: Aidas supports `$`, `.key`, `[index]` and `['key']`.
- That the file a collection's `spec:` names exists and is an OpenAPI 3 document. In a `folder.yaml`, `spec:` is ignored.
- HMAC templates: only `{timestamp}`, `{method}`, `{path}`, `{query}`, `{body}` and `{body_sha256}` are placeholders.
- A timeout between 1 ms and 1 hour (the schema checks only the duration syntax, e.g. `500ms`, `30s`).
- Each extracted variable named only once per request.
- In a mock: route, variant and scenario IDs unique within it, `default:` and scenario choices naming a route and variant that exist, `{{…}}` references limited to `request.*` and the four dynamic values, a delay of at most 60 s, and a `body_file` that stays inside the workspace once symbolic links are followed.
- In a workflow: step IDs unique across nesting (also inside `then`, `else`, loops, branches and `on_timeout`), at most 500 steps and 8 levels of nesting, a delay of at most 10 minutes, a `wait` timeout of at most 1 hour, a run `timeout` of at most 24 hours, rules and `from` sources naming steps that exist, and that every request (an ID, or its path under `.aidas/collections/` without `.yaml`), mock, scenario and listener it names exists, a `wait` names only listeners the workflow lists, and parallel branches never set or extract the same variable (the extract rows of the request files they run count).
- Files over 1 MiB.

## Where the schema is stricter than Aidas

Aidas loads some files the schema refuses, so that a file written by a newer or older version, or edited by hand, still opens:

| The schema refuses | Aidas today |
|---|---|
| Unknown keys without an `x-` prefix | Keeps them and ignores them (a workflow file is refused instead) |
| An auth type it doesn't support, such as `oauth2` | Loads the file and warns; the requests get no auth from it |
| Fields of another auth type (a `username` on `bearer`) | Ignores them |
| `variables` or `operation_name` in a body that isn't `graphql` | Ignores them |
| An ID repeated in `order:` | Warns |
| A `spec:` that isn't a `.yaml`, `.yml` or `.json` path inside the workspace folder and outside `.aidas/` | Warns; the collection has no linked specification |
| A value next to a declared secret's name | Ignores the value and warns |

## Tests

```bash
go test ./...
```

`schema_test.go` validates the example workspace and every file in `testdata/`: everything in `testdata/valid/` must pass and everything in `testdata/invalid/` must fail. File names start with the schema they're checked against (`request-…`, `environment-…`).

## Publishing

A push to `main` publishes the schemas. A Cloudflare Worker named `workspace-schema` serves them as static files at `https://schemas.getaidas.dev/workspace/v1/`, with `Access-Control-Allow-Origin: *` so browser-based tools can fetch them.

- [`scripts/build.sh`](scripts/build.sh) runs the tests, then fills `public/`, the folder the Worker serves (ignored by Git), with `v1/`, [`site/_headers`](site/_headers) and [`site/style.css`](site/style.css). A failing test stops the deploy.
- The home page, [schemas.getaidas.dev](https://schemas.getaidas.dev), lists every schema with its title, description and URL, and shows the editor setup. [`scripts/index`](scripts/index/main.go) generates it from the schema files on each build, so it can't drift from them. To add a schema, add it to `order` (and `matches`) in that program; the build fails if a schema file is missing from it.
- [`wrangler.jsonc`](wrangler.jsonc) names the Worker and attaches `schemas.getaidas.dev` as its custom domain. Its `*.workers.dev` and preview addresses are turned off, so the schemas have one address only.

**Cloudflare setup:** in Workers & Pages, create a Worker from this GitHub repository (Workers Builds), with:

| Setting | Value |
|---|---|
| Worker name | `workspace-schema` (it must match `wrangler.jsonc`) |
| Production branch | `main` |
| Build command | `./scripts/build.sh` |
| Deploy command | `npx wrangler deploy` |

The build needs Go 1.23 or later, which Cloudflare's build image provides. The first deploy creates the `schemas.getaidas.dev` DNS record in the `getaidas.dev` zone.

**Deploying from a computer instead:** run `./scripts/build.sh`, then `npx wrangler deploy`, logged in to the Cloudflare account that owns `getaidas.dev`.

**Check after a deploy:**

```bash
curl -sI https://schemas.getaidas.dev/workspace/v1/request.schema.json
```

It should return `200`, `content-type: application/json` and `access-control-allow-origin: *`. Files are cached for an hour, so a change can take that long to show in browsers.

## Versioning

The major version is part of every `$id` (`/v1/`) and matches `version:` in the files. A change that refuses files the previous schema accepted needs a new major version, along with a migration in Aidas. Published URLs never move: a new major version is added next to `v1/`, which stays served.

## Licence

[Apache License 2.0](LICENSE).
