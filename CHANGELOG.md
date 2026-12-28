# Changelog

## 1.4.0 - 2026-12-27

- Check Go metadata and tracked workspace files. Reject declared packages without an effective rule.

## 1.3.0 - 2026-12-26

- Require Go 1.27.0 across modules and test with the latest Go 1.27 patch release (MOD-1).
- Keep platform and integration checks when removing the Go 1.26 matrix.

## 1.2.0 - 2026-11-16

- Check SQL resource closure and row iteration errors with sqlclosecheck and rowserrcheck.
- Check inherited context propagation with contextcheck.
- Enable six explicit gocritic correctness checks under GEN-5.

## 1.1.0 - 2026-11-15

- Clarify architecture applicability, ownership, error contracts and test layers.
- Add data, algorithm, domain and runtime contract rules.
- Reject ineffective architecture configurations and unmatched rule selectors.
- Enforce explicit enum cases and restore package naming checks.

## 1.0.2 - 2026-11-11

- wrapcheck no longer asks adapters to wrap errors from gatework modules,
  which are already classified (ERR-2).
- nilnil is not applied to test files: fakes return what the interface they
  imitate allows (ERR-6 binds production APIs).

## 1.0.1 - 2026-11-11

- `make fmt` judges only the diff on stdout, so `go run` download messages on
  stderr no longer fail the check in CI.

## 1.0.0 - 2026-11-10

- First release of the gatework Go engineering standard (STANDARD.md).
- Shared golangci-lint v2.15.0 configuration and make targets.
- `stdsync` writes and verifies the distributed files; `archcheck` (moved from
  go-netops) enforces declared package import boundaries.
