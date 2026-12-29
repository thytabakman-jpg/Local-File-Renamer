$ErrorActionPreference = 'Stop'

# This adapter resolves only the stable launcher installed for the current
# Windows user. The launcher selects the active versioned application.
# No version-specific application path, shell command or credential is stored here.
$localAppData = [Environment]::GetFolderPath('LocalApplicationData')
if ([string]::IsNullOrWhiteSpace($localAppData)) {
    [Console]::Error.WriteLine('Local File Renamer: Windows Local AppData was not found for this user.')
    exit 2
}

$launcher = Join-Path $localAppData 'Programs\Local File Renamer MCP\LocalFileRenamer-MCP.exe'
if (-not (Test-Path -LiteralPath $launcher -PathType Leaf)) {
    [Console]::Error.WriteLine('Local File Renamer MCP launcher is not installed. Install the official Windows application first.')
    exit 2
}

& $launcher
$exitCode = $LASTEXITCODE
if ($null -eq $exitCode) { $exitCode = 1 }
exit $exitCode
