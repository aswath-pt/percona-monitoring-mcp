<!--
Thanks for contributing to pmm-mcp!
See CONTRIBUTING.md for the full checklist.
-->

## Summary

<!-- What does this PR change and why? Link the issue it fixes, if any. -->

## Type of change

- [ ] New read-only tool
- [ ] Bug fix
- [ ] Client / config hardening
- [ ] Documentation
- [ ] CI / repo hygiene
- [ ] Other:

## Read-only contract

- [ ] This PR does **not** add any call to a mutating PMM endpoint
      (`POST /…/start`, `PUT`, `DELETE`, etc.).
- [ ] If it does, I've explained why in the summary and gated it behind an
      opt-in the operator must set explicitly.

## Verification

- [ ] `go vet ./...` passes
- [ ] `go test ./...` passes
- [ ] I ran the server against a live PMM instance (version: <!-- e.g. 3.6.0 -->)
      and confirmed the new/changed tool returns the expected data.

## Notes for reviewers

<!-- Anything subtle worth flagging: schema quirks, PMM version compatibility,
     behavior differences from the previous implementation. -->
