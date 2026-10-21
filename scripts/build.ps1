$ErrorActionPreference = 'Stop'

Push-Location (Split-Path -Parent $PSScriptRoot)
try {
    New-Item -ItemType Directory -Path dist -Force | Out-Null

    go build -o dist/stelis-server.exe ./cmd/server
    if ($LASTEXITCODE -ne 0) { throw 'Server build failed.' }

    go build -o dist/stelis-tui.exe ./cmd/tui
    if ($LASTEXITCODE -ne 0) { throw 'TUI build failed.' }

    New-Item -ItemType Directory -Path dist/resources/config -Force | Out-Null
    Copy-Item -LiteralPath resources/config/config.yaml -Destination dist/resources/config/config.yaml -Force
    Copy-Item -LiteralPath VERSION -Destination dist/VERSION -Force

    Compress-Archive -LiteralPath dist/stelis-server.exe, dist/stelis-tui.exe, dist/resources, dist/VERSION -DestinationPath dist/stelis-windows.zip -Force
} finally {
    Pop-Location
}
