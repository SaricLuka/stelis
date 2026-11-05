$ErrorActionPreference = 'Stop'

Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    New-Item -ItemType Directory -Path dist -Force | Out-Null

    go build -o dist/stelis-server.exe ./cmd/server
    if ($LASTEXITCODE -ne 0) { throw 'Server build failed.' }

    Copy-Item -LiteralPath .env.example -Destination dist/.env.example -Force

    Compress-Archive -LiteralPath dist/stelis-server.exe, dist/.env.example -DestinationPath dist/stelis-windows.zip -Force
} finally {
    Pop-Location
}
