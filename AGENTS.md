# Workspace schema maintenance

These schemas describe the workspace files implemented in `../aidas-core/internal/workspace` and documented in `../project-docs/WORKSPACE_FORMAT.md`. When changing a schema, format version, filename, `$id`, or hosted URL, review the core parser, file-creation schema comments in `schema_comments.go`, tests, and format documentation together. Preserve compatibility for existing files and do not point generated files to URLs before those schemas are available. Run this repository's tests and the relevant core tests. Do not deploy or publish without authorization.
