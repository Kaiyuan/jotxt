# Repository instructions

## Releases, tags, and version numbers

- **Never create, move, delete, or push git tags or GitHub Releases.** Version
  tags and GitHub Releases are created only by the repository owner.
- When a task asks to bump a version, update the version files, docs, and
  changelog only. Stop there; do not tag the commit.
- Do not run `git tag`, `git push --tags`, `gh release create`, or any command
  that publishes a release.
- A GitHub Release created by the owner is the single source of truth for a
  version. If a release is needed, state what remains for the owner (tag and
  GitHub Release) and stop.
