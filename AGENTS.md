# FusionGate

- Bump once per product update with `bash dev bump` unless a major or extraordinary update was requested (`bump-major` or `bump-extra`). Replace the changelog placeholder. A version-only correction needs no further bump. Keep the sidebar wired to `fusiongate.Version`; test changes to release behavior.
- Before pushing, run `bash dev check --base origin/main` with web dependencies installed. If Go is outdated, use a patched toolchain compatible with `go.mod` and CGO. For console changes, edit `web/`, run `bash dev build-web` and commit the embedded assets too.
- Never commit credentials, secrets, `.env` files, databases or deployment data.
- Commit and push before deploying through `deploy/deploy-from-origin.sh`. Never edit deployed app or release trees or bypass deployment checks. Keep production in sync with `origin/main` except during deliberate rollback. Verify `/healthz` reports the intended version and real commit on `origin/main`.
