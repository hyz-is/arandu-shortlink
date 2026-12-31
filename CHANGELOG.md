# Changelog

Everything worth knowing about a release of Short link is recorded here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
the versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

A published module version is immutable: Go serves it from the proxy forever, so
a release is corrected by another release and never by moving a tag.

## [Unreleased]

## [0.1.0] - 2026-12-31

### Added

- Short links in one table: `20261231_0001_create_short_links`.
- `Service.Issue`, under `ActionIssue`, gives a target a link of five drawn
  characters, and `Service.Retire`, under `ActionRetire`, ends it for good.
- `Service.Find` and `Service.Open`, under `ActionOpen`: a link is public.
- `Service.Middleware` and `Service.Handler`, which answer the short domain.
