# Push a new release

Releases are driven by **pushing a version tag** (`v*`). Pushing a tag triggers the Release workflow, which runs tests, builds all binaries, generates changelog from commits since the previous tag, and creates a GitHub Release with assets.

## Steps

1. **Optional: sanity check locally**
   - Run tests: `go test ./...` (or `nix develop --command go test ./...`)
   - Build: `make build` or `make build_all`

2. **Create and push the version tag**
   - Replace `vX.Y.Z` with the desired version (e.g. `v1.0.0`, `v0.2.1`).
   - Annotated tag (recommended; use as release message):
     ```bash
     git tag -a vX.Y.Z -m "Release vX.Y.Z"
     git push origin vX.Y.Z
     ```
   - Lightweight tag:
     ```bash
     git tag vX.Y.Z
     git push origin vX.Y.Z
     ```

3. **CI does the rest**
   - On push of the tag, `.github/workflows/release.yml` runs: test, `make build_all`, changelog from last tag, then creates the GitHub Release with darwin/linux amd64/arm64 binaries.

## Notes

- Tag must match `v*` (e.g. `v1.0.0`). Non-`v*` tags do not trigger the release workflow.
- Ensure the repo is clean and you’ve pushed the commits you want included before tagging.
- To re-run or fix a release, delete the tag locally and on the remote, fix, then re-tag and push (or create a new version tag).
