# Security policy

## Supported versions

The latest minor release of Short link receives security fixes. Older minor
releases do not: a published Go module version is immutable, so a fix is a new
release rather than a moved tag.

## Reporting a vulnerability

Report it privately, through GitHub's advisory form:

<https://github.com/hyz-is/arandu-shortlink/security/advisories/new>

Do not open a public issue and do not describe the problem in a pull request.
A report that arrives in public is a report every reader of this repository can
act on before there is a release to upgrade to.

Include what you need to reproduce it: the version, the wiring, and the request
or call that triggers it.

Expect an acknowledgement within a few days. If the report is confirmed, the
fix, the release and the advisory are published together, and you are credited
unless you ask not to be.

## What is in scope

- a link that leads anywhere `Config.Locate` did not answer;
- a page the application hides that a link opens or describes;
- a retired code that opens somebody else's page;
- a Model reached before the Grant was checked, or a tenant taken from anywhere
  but `data.Tenant(g)`;
- data about a visitor kept in the table or written to a log.

## What is not

- A vulnerability in the framework itself. Report that to the framework.
- Somebody finding a link by trying codes. A link is public and opens a page that
  is public too.
