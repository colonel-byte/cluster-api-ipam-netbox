# cluster-api-ipam-provider-netbox

[![Latest Release](https://img.shields.io/github/v/release/colonel-byte/cluster-api-ipam-provider-netbox)](https://github.com/colonel-byte/cluster-api-ipam-provider-netbox/releases)
[![Build Status](https://img.shields.io/github/actions/workflow/status/colonel-byte/cluster-api-ipam-provider-netbox/release.yaml)](https://github.com/colonel-byte/cluster-api-ipam-provider-netbox/actions/workflows/release.yaml)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/colonel-byte/cluster-api-ipam-provider-netbox/badge)](https://securityscorecards.dev/viewer/?uri=github.com/colonel-byte/cluster-api-ipam-provider-netbox)

A [Cluster API](https://cluster-api.sigs.k8s.io/) IPAM provider backed by [NetBox](https://netbox.dev/). It satisfies CAPI's IPAM contract (`ipam.cluster.x-k8s.io`): infrastructure providers create `IPAddressClaim`s against a `NetBoxIPPool` or `GlobalNetBoxIPPool`, and this controller allocates the address atomically from a NetBox Prefix, writes the claim's identity back into NetBox for idempotency, and releases the address when the claim is deleted. NetBox stays the source of truth for every address a cluster holds.

It is built for air-gapped and offline networks: the module is fully vendored, the release builds with `GOPROXY=off`, and the controller needs to reach only the Kubernetes API server and the NetBox API.

## Status

Early development. The architecture and roadmap live in [`dist/PLAN.md`](https://github.com/colonel-byte/cluster-api-ipam-provider-netbox/blob/main/dist/PLAN.md); CRDs, the NetBox client, and the controllers are landing as stacked pull requests. Nothing is released yet.

## How it works

Two reconciliation loops:

1. **Pool reconciler** (`NetBoxIPPool`, namespaced; `GlobalNetBoxIPPool`, cluster-scoped): validates NetBox credentials, resolves the target NetBox Prefix, resolves the gateway, and reports capacity and health in `.status`.
2. **Claim reconciler**: watches CAPI `IPAddressClaim`s referencing NetBox pools, reserves the next available IP via NetBox's atomic `available-ips` endpoint, creates the Kubernetes `IPAddress`, and deletes (or deprecates) the NetBox IP when the claim goes away. A `capi_claim_uid` custom field on the NetBox IP makes allocation idempotent across controller restarts.

### NetBox prerequisites

- A service-account API token with `view` on `ipam.prefix` and `view`/`add`/`change`/`delete` on `ipam.ipaddress` (see `dist/PLAN.md` §6 for constraint-scoped permissions).
- A `capi_claim_uid` custom field (type Text) on **IPAM > IP address**, created ahead of time.

## Development

Build and generation run through [mage](https://magefile.org/); plain Go commands work for everything else. Exclude `./magefiles/...` from bare `go build`/`go vet` - it needs mage's build tag.

```sh
go run ./magefiles/core -l                  # list every target
go run ./magefiles/core generate:document   # regenerate docs/index.md, docs/security.md, docs/SUMMARY.md
go run ./magefiles/core dev:vendor          # go mod tidy, then go mod vendor
go run ./magefiles/core dev:verifyVendor    # go mod verify, then a GOPROXY=off build
```

The build is vendored and offline by requirement: `vendor/` is committed, and a change to the dependency graph is not finished until `vendor/` is rewritten in the same change. `.github/workflows/check-go-mod.yaml` enforces it.

Documentation is an [mdBook](https://rust-lang.github.io/mdBook/) published from `docs/` to [colonel-byte.github.io/cluster-api-ipam-provider-netbox](https://colonel-byte.github.io/cluster-api-ipam-provider-netbox). `docs/index.md`, `docs/security.md`, and `docs/SUMMARY.md` are generated - edit `README.md` or `.github/SECURITY.md` and run `generate:document`.
