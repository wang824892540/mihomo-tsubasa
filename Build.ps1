$ErrorActionPreference='Stop'
$env:CGO_ENABLED='0'
Push-Location "$PSScriptRoot\mihomo-1.19.24"
try {
 go test -mod=readonly ./adapter/outbound -run TestTsubasa -count=1
 if($LASTEXITCODE){throw 'tests failed'}
 go build -mod=readonly -trimpath -buildvcs=false -ldflags '-s -w -X github.com/metacubex/mihomo/constant.Version=v1.19.24-tsubasa.314.67.2 -X github.com/metacubex/mihomo/constant.BuildTime=2026-12-25' -o ../mihomo.exe .
 if($LASTEXITCODE){throw 'build failed'}
 Get-FileHash ../mihomo.exe -Algorithm SHA256
} finally { Pop-Location }
