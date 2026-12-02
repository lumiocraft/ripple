# Builds both Windows architectures and a zip, the same way the release
# workflow does. Run from the repo root:  .\build.ps1
$ErrorActionPreference = "Stop"
$v = "1.0.0"
go test ./...
New-Item -ItemType Directory -Force dist | Out-Null
foreach ($arch in 'amd64','arm64') {
  $env:GOOS = 'windows'; $env:GOARCH = $arch
  go build -trimpath -ldflags "-s -w -H=windowsgui -X main.version=$v" -o "dist/ripple.exe" ./cmd/ripple
  $dir = "dist/ripple-$v-windows-$arch"
  New-Item -ItemType Directory -Force $dir | Out-Null
  Move-Item -Force dist/ripple.exe "$dir/ripple.exe"
  Copy-Item README.md, LICENSE $dir
  Compress-Archive -Force -Path "$dir/*" -DestinationPath "dist/ripple-$v-windows-$arch.zip"
}
Write-Host "Built dist/ripple-$v-windows-amd64.zip and arm64.zip"
