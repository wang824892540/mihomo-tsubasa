# Tsubasa for Mihomo — Clean Upstream Adapter

This branch is rebuilt from the initial native Mihomo adapter commit (`5642307`) and synced to official Tsubasa Go module `v1.313.05`. It intentionally contains no custom recovery, fast-FEC, fast-recovery, tunnel-DNS cache, privacy log, guard group, DPAPI, or custom server patches.

## Supported proxy fields

```yaml
proxies:
  - name: Tsubasa-JP
    type: tsubasa
    server: jp.nanoo.uk
    port: 15300
    password: "your-password"
    udp: true
    mtu: 1452
    paths: 4
    fec:
      enabled: true
      gen: 16
      min: 1
      target: 0.001
      harq: true
    obfs:
      enabled: true
      prefix: tls
```

Fields such as `fast-fec`, `fast-recovery`, `cc`, `warmup`, `keepalive`, `tunnel-dns`, `password-dpapi`, `privacy-logs` and `guard-group` are not part of this clean adapter. Do not include them in a profile used with this build.

## Build

Requires Go 1.27.5 or newer. Run PowerShell from this directory:

```powershell
.\Build.ps1
```

This builds `mihomo.exe` with version label `v1.19.24-tsubasa.312.25` and tests the adapter package.

Build the official Linux ARM64 server binary with:

```powershell
.\Build-Server.ps1
```

The resulting `tsubasa-tun-arm64` is built from the unmodified official `v1.313.05` source. For multiple devices, use the official server flag `-multi`. Wire disguise is selected by the client; the new server automatically responds to the received disguise and does not require `-obfs` or `-look`.

## Verification scope

- Adapter tests pass against Tsubasa `v1.313.05`.
- Clean Windows client was tested through three successful HTTPS requests against the existing v310.34 Japanese service.
- Official source is used as-is; only project build metadata and this documentation are local changes.

Licenses remain in `mihomo-1.19.24` and `tsubasa-1.313.05`. Personal noncommercial use only; do not redistribute publicly.

## Official multi-server addresses

The adapter maps an optional `servers` list directly to the official relay client. It does not implement its own switching:

```yaml
proxies:
  - name: Tsubasa-Auto
    type: tsubasa
    password: "shared server password"
    udp: true
    mtu: 1452
    paths: 4
    servers:
      - server: jp.nanoo.uk
        port: 15300
      - server: us.nanoo.uk
        port: 15300
    fec: {enabled: true, gen: 16, min: 1, target: 0.001, harq: true}
    obfs: {enabled: true, prefix: tls}
```

All addresses share one password. Legacy `server` + `port` remains supported when `servers` is omitted. Official failover runs after an initial session exists and switches when the active server's paths are all silent under traffic. Put a normally reachable server first; the official client does not use a later address to establish its very first session when the first address is unreachable from startup.

