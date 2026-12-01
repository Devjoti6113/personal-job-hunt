# 21: Release binaries

**What to build:** The maintainer pushes one version tag, and a GitHub Release appears with prebuilt `bpe` binaries for every OS. A student downloads one file and needs no Go toolchain.

**Blocked by:** 01 (Tracer)

**Status:** ready-for-agent

- [ ] A GitHub Actions workflow runs on `v*` tags. It builds `bpe` with plain `go build` for darwin/amd64, darwin/arm64, linux/amd64, linux/arm64 and windows/amd64.
- [ ] The binaries are attached to the tag's GitHub Release, with names that show the OS and architecture, plus a checksums file.
- [ ] The workflow adds no build tool beyond the Go toolchain and the GitHub CLI.
- [ ] `bpe version` prints the tag the binary was built from (`dev` for a local build).
- [ ] Verified by pushing a test tag on a fork or a pre-release, and recorded in this ticket's comments.

## Comments
