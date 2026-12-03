# Security Policy

## Supported versions

This project is pre-1.0 and releases from `main` on every conventional commit that warrants one, so fixes land in a new minor release rather than being backported. Only the most recent release line receives security fixes; upgrade before reporting an issue against an older tag.

| Version               | Supported |
| --------------------- | --------- |
| Latest `v0.x` release | Yes       |
| Any earlier release   | No        |

## Reporting a vulnerability

Report privately through GitHub: **[open a draft advisory](https://github.com/colonel-byte/cluster-api-ipam-provider-netbox/security/advisories/new)**. Do not open a public issue, and do not include a working exploit against a third party's system.

You should expect an acknowledgement within 3 business days and an assessment -- whether we consider it a vulnerability, and the severity we assign -- within 10 business days. Confirmed issues are fixed in the next release, and we aim to publish the advisory within 90 days of the report, sooner when a fix is already out. You will be credited in the advisory unless you ask not to be.

Include the version you are running, the host OS, the commands that reproduce the behaviour, and what an attacker gains.

## Scope

In scope: the controller binary and the packages under the module root; handling of the NetBox API token loaded from the referenced Kubernetes Secret (it must never appear in logs, events, or CRD status); the controller writing to NetBox objects outside the pools it was told to manage, or to Kubernetes `IPAddress` objects not owned by a claim it reconciles; the RBAC shipped in `config/`; the signing and verification path; and the release workflow and the artifacts it publishes.

Out of scope: vulnerabilities in NetBox, Cluster API, or other upstream components this project depends on -- report those to the project that owns them; anything that requires an attacker to already hold cluster-admin or the controller's own ServiceAccount token; over-allocation or denial of addresses by a user who is authorized to create `IPAddressClaim`s against a pool; a NetBox service-account token granted broader permissions than the documented minimum; and misconfiguration of a user's own cluster or NetBox instance.

## Verifying a release

Release archives and `checksums.txt` are signed with cosign using the key whose public half is [`cosign.pub`](https://github.com/colonel-byte/cluster-api-ipam-provider-netbox/blob/main/cosign.pub) in this repository, and archives ship with an SBOM.

```console
cosign verify-blob --key cosign.pub --bundle checksums.txt.sigstore.json checksums.txt
```

See [the GoReleaser reference](../docs/workflows/release.md) for the full set of published artifacts.

## Security in CI

Pull requests and `main` are scanned by CodeQL, dependencies are updated by Renovate, and supply-chain practices are scored weekly by OpenSSF Scorecard. Results appear in the repository's Security tab.

The vendored `vendor/` tree is a deliberate choice for offline builds and is excluded from content-reading hooks; dependency updates flow through Renovate against `go.mod`, not hand-edits under `vendor/`.
