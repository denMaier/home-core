# home-core

Shared Go library and embedded web UI for proxy-driven homepages such as [traefik-home](https://github.com/denMaier/traefik-home) and [zoraxy-home](https://github.com/denMaier/zoraxy-home).

It provides everything that is not proxy-specific:

- OIDC sign-in (PKCE, nonce, silent SSO `prompt=none`, RP-initiated logout, back-channel logout)
- Local password accounts with bcrypt and rate limiting
- Per-user home screen layouts, folders, dock and theme persistence (`users.json`)
- Pattern-based `AccessRule`s (domain globs and `router:` globs), optional proxy route tags, and per-app overrides (`config.json`)
- Built-in and custom themes with live preview
- Embedded vanilla-JS home screen and `/settings/` admin UI

Proxy satellite repos only implement `homecore.RouteProvider` (`Routes()`, `Sync()`, `Status()`) and wire `homecore.NewApp(...)` into their own entrypoint.

## Usage

```go
app, err := homecore.NewApp(dataDir, routeProvider, homecore.Options{
    ProxyName:    "Traefik",
    HeaderToken:  "traefik-home",
    CookiePrefix: "th",
})
```

## Development

```sh
make test  # gofmt + go vet + unit tests
```

## License

[AGPL-3.0](LICENSE).
