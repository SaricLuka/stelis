$ErrorActionPreference = 'Stop'

Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    New-Item -ItemType Directory -Path dist -Force | Out-Null

    go build -o dist/stelis-server.exe ./cmd/server
    if ($LASTEXITCODE -ne 0) { throw 'Server build failed.' }

    New-Item -ItemType Directory -Path dist/server/resources/config -Force | Out-Null
    Copy-Item -LiteralPath server/resources/config/config.yaml -Destination dist/server/resources/config/config.yaml -Force

    Compress-Archive -LiteralPath dist/stelis-server.exe, dist/server -DestinationPath dist/stelis-windows.zip -Force
} finally {
    Pop-Location
}
