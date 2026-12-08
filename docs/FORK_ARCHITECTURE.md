# Bifrost fork architecture

## Branches and upstream sync

`main` is the fork trunk. It starts at the Apache-2.0 OSS release `transports/v2.8.0` at commit `310ffd6e4a27231083399c5f206b5ef8265f95e4`. `dev` records the original upstream snapshot. `origin` points to the fork and `upstream` points to `https://github.com/maximhq/bifrost.git`.

Fetch `upstream/main` and the relevant release tags when evaluating an update. Cherry-pick narrowly scoped fixes with `git cherry-pick -x` on a topic branch. Record the upstream revision, inspect module and license boundaries, and run focused tests and the embedded UI smoke test before merging. Review stable upgrades on a separate integration branch so changes to Go modules, the UI extension points and data migrations can be validated together. Preserve the upstream `LICENSE` and `THIRD_PARTY_NOTICES.md`.

## Three-zone boundary

| Zone | Scope | Policy |
| --- | --- | --- |
| Frozen | `core/providers/`, `transports/bifrost-http/integrations/` and worker queue logic in `core/bifrost.go` | Follow upstream. Integrate applicable upstream fixes through the sync process. |
| Official seam | Plugins, management handlers, the model catalog and its file sources, and `ui/app/enterprise/` | Build here first. Keep adapters at their documented interfaces and keep backend authorizations at the server. |
| Targeted surgical | Shared UI shell, build wiring and narrow runtime changes where seams are insufficient | Keep each patch focused and cover it with a regression check so it is easy to replay at the next release. |

The checked-in UI slot contains the fork's module views. Vite and TypeScript resolve `@enterprise/*` and `@schemas/*` through the same paths, using the OSS exports for gaps. The fork build uses OSS backend authentication and API capabilities. Planned views render their availability locally. The existing language menu supports Simplified Chinese and persists the selected locale. The fork UI suppresses the upstream update and demo prompts.

## Offline runtime

- Set `BIFROST_OFFLINE_MODE=true` or `1` on the gateway and CLI. The pricing, model-parameter and MCP library synchronizers skip remote sources on startup, scheduled refreshes and manual refreshes.
- Existing catalog rows remain available. To seed a new offline installation, configure `framework.pricing.pricing_url`, `framework.pricing.model_parameters_url` and `framework.pricing.mcp_library_url` with mounted `file://` sources. See the upstream [local catalog example](../examples/configs/withlocalpricingfiles/README.md). If a source is remote and there are no stored rows, that catalog starts empty. Supply trusted pricing data before relying on calculated usage costs.
- RSS settings and items report that news is disabled. Creating or updating a feed is disabled while network validation is unavailable. Saved settings and feeds remain in the store.
- The CLI skips background update checks and disables the explicit `update` command in offline mode. Set `BIFROST_DISABLE_UPDATE_CHECK=true` or `1` to suppress only the background check. The upstream `BIFROST_NO_UPDATE_CHECK` flag still works.
- These switches control the built-in catalog, news and update operations. Configured inference providers, MCP clients, plugins and other integrations follow their own networking settings.

## Local development and builds

This baseline declares Go 1.27.4 and uses Node.js 24.13 or newer. From the repository root, build the UI before compiling the HTTP server so the server can embed it.

```sh
(cd ui && npm ci && npm run build)
(cd transports/bifrost-http && GOWORK=off go build -o /tmp/bifrost-http .)
(cd cli && GOWORK=off go build -o /tmp/bifrost .)
```

`npm run build` runs Vite, TypeScript and `copy-build`. `make build` builds the same embedded UI and HTTP server. The transport module uses this checkout's framework so the offline code is included in standalone and container builds. Run `npm run i18n:check` from `ui/` to verify translation catalogs.

For local UI development, start the built server with a disposable app directory. Then start the Vite dev server from `ui/`, setting `BIFROST_PORT` to match the HTTP server port.

```sh
BIFROST_OFFLINE_MODE=true /tmp/bifrost-http -host 127.0.0.1 -port 18980 -app-dir "$(mktemp -d)"
(cd ui && BIFROST_PORT=18980 npm run dev)
```

## Roadmap

1. **Phase 1** adds RBAC and SSO with server-side authorization, access profiles and project scope, Skills authorization with ZIP ingestion and SAST checks, a `CONFIDENTIAL → INTRANET` routing plugin, an OpenAPI MCP allowlist, and virtual-key audit events.
2. **Phase 2** adds administrative and employee portals, approval workflows and a self-service employee home for requests, keys, access and usage.
3. **Phase 3** adds an immutable billing ledger for input, output, cache-read and cache-write units. Record the applicable `pricing_version` on each entry and keep the external Java Dubbo MCP bridge independently deployed.
