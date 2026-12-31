## Summary
<!-- What does this PR change and why? -->

## Type of Change
- [ ] New standalone Go module (`modules/<name>/`)
- [ ] Enhancement / bug fix in existing module or `cmd/juice` / `pkg/juicekit`
- [ ] Documentation / Docbook / Governance update
- [ ] Preset / Oh My Posh theme update

## Checklist
- [ ] Standalone build works (`GOWORK=off`, `CGO_ENABLED=0`) for touched Go modules
- [ ] No embedded web servers / HTTP dashboards added (v4 zero-web rule)
- [ ] Updated `docs/modules/<name>.md` and `docs/assets/data/modules.json` (if module/CLI changed)
- [ ] Re-ran `.\scripts\build-docs-bundle.ps1` (if `docs/assets/data/modules.json` or any doc Markdown changed)
- [ ] Ran relevant unit tests or `.\scripts\verify-parity.ps1`
