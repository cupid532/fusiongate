# FusionGate

| Rule | Enforced by |
| --- | --- |
| Never commit credentials, secrets, `.env` files, databases or deployment data. | `.gitignore`; `scripts/test_release.py::test_no_tracked_secrets_or_deployment_data` |
| Never edit deployed app or release trees or bypass deployment checks. Keep production in sync with `origin/main` except during deliberate rollback. | `deploy/deploy-from-origin.sh`; `dev check-release` |
| Verify with `bash dev check`; CI runs the same command. | `dev`; `.github/workflows/ci.yml`; `.github/workflows/container.yml`; `scripts/test_release.py::test_ci_runs_the_same_repository_check` |
