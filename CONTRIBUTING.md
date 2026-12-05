# Contributing to AToR

Thank you for helping improve AToR. Contributions should keep the runtime predictable, permission-aware, and easy to operate from both the CLI and the local console.

## Before you start

- Search existing issues and pull requests before opening a new one.
- For a substantial feature or behavior change, open an issue first to discuss the design.
- Keep changes focused and explain the user-facing behavior in the pull request description.

## Development setup

AToR requires Go 1.26 or newer. From the repository root:

```bash
make build
go test ./...
go vet ./...
test -z "$(gofmt -l .)"
```

If you change the product site or documentation:

```bash
cd site
npm run build
npm run check
```

## Pull requests

- Add or update focused tests for behavior you change.
- Update the relevant README, guide, example, or UI walkthrough when user-facing behavior changes.
- Keep permissions, mounts, model selection, and error handling explicit.
- Do not commit credentials, model files, local runtime state, generated secrets, or workspace data.
- Ensure CI passes before requesting review.

## Commit and review guidance

Use a clear commit subject that describes the change. In the pull request, include the problem, the resulting behavior, validation performed, and any compatibility or migration notes.
