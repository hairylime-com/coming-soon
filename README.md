# Hairylime website fallback

Self-contained static HTTP error pages, served directly by Caddy without a runtime,
database, container or external assets. Supports 404, 410, 418, 502, 503 and 504.
503 includes Retry-After: 3600. The original browser URL remains unchanged.
Each response forbids caching and indexing.

## Caddy installation

From a checked-out release, install `static/*.html` into `/srv/www/fallback`
and `caddy/fallback.caddy` into `/etc/caddy/fallback.caddy` (root-owned,
readable by Caddy). Back up the current Caddy configuration outside any import
glob before editing. Import the snippet file once at the top level:

```caddyfile
import /etc/caddy/fallback.caddy

coming-soon.example.com {
    import fallback-503
}
```

For a deliberately disabled site retain its hostname, TLS and access controls;
replace the terminal proxy with `import fallback-503` or, only when permanently
retired, `import fallback-response 410`. For temporary upstream failures, retain
the proxy and add `import fallback-upstream-errors` to the site block. It handles
Caddy-generated 502/504 errors only, not application HTTP error responses. A
timeout is displayed using whichever gateway status Caddy actually emits.
Use `import fallback-response 404` for an already-authorised unknown-host
route only; do not add wildcard certificates or change TLS policy.
Existing authentication and deny rules must precede the fallback.

Validate and reload using the existing service:
```sh
sudo caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile
sudo systemctl reload caddy
curl -i https://coming-soon.example.com/
```
Verify the actual 503 and headers, then the affected and previously healthy
sites. To restore an individual upstream, restore its saved routing block,
validate and reload. To roll back a failed release, restore the timestamped
configuration and static content backup, validate and reload. Keep the
production inventory and original upstream destinations in private operations
documentation, not this public repository.

## Legacy Cloud2 placeholder

The original Go application remains supported for existing Cloud2 deployments.
Go 1.22+, standard library only. Set APP_NAME, APP_MESSAGE and PORT (default
8080). The legacy application serves its placeholder and /healthz as HTTP 200;
it is not the Caddy fallback. Run `go test ./...` and `go build ./...`.

Licensed under MIT.
