$ErrorActionPreference='Stop'
$env:CGO_ENABLED='0'
$env:GOOS='linux'
$env:GOARCH='arm64'
Push-Location "$PSScriptRoot\tsubasa-1.313.90"
try {
 go build -mod=readonly -trimpath -buildvcs=false -ldflags '-s -w -X github.com/AFK-in-RL/tsubasa/version.Version=313.90' -o ../tsubasa-tun-arm64 ./cmd/tsubasa-tun
 if($LASTEXITCODE){throw 'build failed'}
 Get-FileHash ../tsubasa-tun-arm64 -Algorithm SHA256
} finally { Pop-Location }
