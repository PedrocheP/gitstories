## What does this change and why?

<!-- A short description. Link the issue if there is one. -->

## Checklist

Rules from [AGENTS.md](../AGENTS.md):

- [ ] `gofmt -l .` prints nothing
- [ ] `go vet ./...` passes
- [ ] `go test ./...` passes
- [ ] No network calls were added (gitstories is 100 % offline)
- [ ] User-facing strings are in `internal/i18n` only
- [ ] I touched only the files this change needs
- [ ] No new dependency (or I explain why below)
