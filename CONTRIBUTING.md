# Contributing to sys-matrix-ci

Thanks for contributing! Keep scripts POSIX/bash-safe, Go code zero-dependency, and every target profile reproducible in CI.

## Local Verification Checklist

```bash
make lint
asg scan . --fail-on low --max-slop-score 0
```

## Guidelines
- Keep `go.mod` free of external runtime dependencies (`CGO_ENABLED=0` static build).
- Validate all shell scripts with `bash -n scripts/*.sh`.
- Update `CHANGELOG.md` under `[Unreleased]` for bugfixes, profile updates, or new ELF policy gates.
