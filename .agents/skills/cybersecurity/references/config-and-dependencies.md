# Config and Dependency Checklist

## Repository
- `.env*` is ignored by git and `.env.example` holds placeholders only. Check with `git ls-files | grep -i env`.
- No keys, certificates, dumps, or service-account files are tracked.

## Runtime config
- Debug mode, verbose errors, and API docs are off or protected in production.
- The app refuses to start without required secrets. No fallback such as `JWT_SECRET || "secret"`.
- CORS does not reflect any origin while allowing credentials.
- TLS verification is not disabled. Security headers (CSP, `frame-ancestors`) are set where the project controls them.
- Third-party CDN scripts use Subresource Integrity.

## Containers, infrastructure, CI
- Secrets are not in `Dockerfile` `ENV`/`ARG`, image layers, or compose files. `.dockerignore` excludes `.env` and `.git`.
- Databases, caches, and admin panels are not published on public interfaces, and have no default password.
- Cloud and database roles have only the access they need.
- CI does not print secrets, and does not run untrusted pull request code with secrets available.

## Dependencies
Run the auditor that matches the lockfile: `npm audit`, `pnpm audit`, `yarn npm audit`, `composer audit`, `pip-audit`, `bundle audit`, `govulncheck ./...`, `cargo audit`. They send package names and versions to a public registry. If the tool is not installed, say so and ask before installing it.

- Report a vulnerability at the level this project is exposed to. Development-only or unreachable packages rank lower.
- Never run `audit fix --force` as part of the audit.
- Check that the lockfile is committed, and note abandoned packages in sensitive paths.
