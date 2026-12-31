---
name: shortlink-release
description: Get arandu-shortlink green, declared and published. Use when the request is to "run the gates", "update arandu.mod.toml", "add a dependency", "bump the framework", "tag a release", "publish it" or "write the changelog".
license: MIT
---

# Getting it green and out

1. Run the gates of `AGENTS.md`, with `GOWORK=off`.
2. `arandu.mod.toml` declares `framework = ">= 0.72"`, the minor version `go.mod`
   requires, and the capabilities the code uses. The suite compares both.
3. Move what is in `[Unreleased]` of `CHANGELOG.md` under `## [X.Y.Z] - date`, and
   write `## vX.Y.Z` in `UPGRADE.md`. Every action and every migration is named
   there.
4. Commit, push, wait for CI, then tag `vX.Y.Z` and push the tag. The release
   workflow publishes the entry.

A published version is immutable: a mistake is corrected by another release.
