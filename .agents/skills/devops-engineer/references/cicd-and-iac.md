# CI/CD and Infrastructure as Code

## Pipeline

On a pull request: install from lockfile → lint and types → unit tests → build → integration tests → dependency and secret scan.
On main: build one image tagged with the commit SHA → deploy to staging → smoke test → approve → promote the **same** image to production → verify → roll back automatically on failure.

Aim for under ten minutes on pull requests. Run independent jobs in parallel and cache dependencies by lockfile hash. Fix or quarantine flaky tests promptly; ignored red builds are worse than none.

## GitHub Actions hardening

- Set `permissions: contents: read` at the top and widen per job.
- Pin third-party actions to a full commit SHA. Tags can be moved.
- Use OIDC to assume cloud roles, restricted by repository and branch or environment.
- Never run untrusted pull request code under `pull_request_target` with secrets.
- Do not interpolate `${{ github.event.* }}` into `run:`; pass it through `env`, since titles and branch names can inject shell commands.
- Use `concurrency` to stop overlapping deploys, and protected environments for production.

## Terraform and similar

- Remote state with locking and encryption. State contains secrets in plain text, so restrict access.
- Separate state per environment. Small states limit the blast radius.
- Review the plan; look for `destroy` and `forces replacement` on stateful resources. Apply the saved plan that was reviewed.
- Set `prevent_destroy` on databases, and also use the provider's deletion protection.
- Pin provider versions and commit the lock file.
- Bring manual changes back through import. Detect drift on a schedule.
- Write a module after the second or third repetition, not before the first.

## Secrets

- Source: cloud secret manager, Vault, or the platform's store. SOPS works for encrypted files in Git.
- Separate values per environment, with least-privilege access and a rotation procedure.
- If a secret reaches Git, revoke it first. Rewriting history does not undo exposure.
- Build-time values in frontend bundles are public.

## Rollback

Keep the previous artifact available and the command documented. Schema changes must work with the previous code. If data was transformed, plan a forward fix. Rehearse it.
