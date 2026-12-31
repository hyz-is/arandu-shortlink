# Skills

| skill | when it fires |
| --- | --- |
| `shortlink-package` | installing and wiring this package **into an application** |
| `shortlink-release` | the gates, the manifest, a dependency, a version, a tag |

`shortlink-package` carries `audience: app` in its frontmatter: `aru skills:sync`
copies it into an application whose `go.mod` requires this package.
