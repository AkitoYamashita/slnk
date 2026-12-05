param([string]$InstallDir = "$HOME/bin", [string]$MisePath)
$ErrorActionPreference = 'Stop'
[IO.Directory]::CreateDirectory($InstallDir) | Out-Null
$target = Join-Path $InstallDir 'herdr.exe'
if ((Test-Path -LiteralPath $target) -or (Get-Command herdr -CommandType Application -ErrorAction SilentlyContinue)) {
    Write-Host '[SKIP] herdr already exists'
    return
}
$mise = $MisePath
if (!$PSBoundParameters.ContainsKey('MisePath')) {
    $mise = Join-Path $InstallDir 'mise.exe'
    if (!(Test-Path -LiteralPath $mise -PathType Leaf)) { $mise = (Get-Command mise -CommandType Application -ErrorAction Stop).Source }
}
$mise = (Get-Item -LiteralPath $mise -ErrorAction Stop).FullName
$work = Join-Path ([IO.Path]::GetTempPath()) ('slnk-herdr-' + [guid]::NewGuid())
try {
    & $mise install-into herdr@latest $work
    if ($LASTEXITCODE -ne 0) { throw "mise install-into failed: $LASTEXITCODE" }
    $binary = Get-ChildItem -LiteralPath $work -Filter herdr.exe -File -Recurse | Select-Object -First 1
    if (!$binary) { throw 'Missing herdr.exe' }
    [IO.File]::Copy($binary.FullName, $target, $false)
    Write-Host "[OK] installed: $target"
} finally {
    $tempRoot = [IO.Path]::GetFullPath([IO.Path]::GetTempPath()).TrimEnd('\','/')
    if ([IO.Path]::GetDirectoryName([IO.Path]::GetFullPath($work)) -eq $tempRoot -and (Test-Path -LiteralPath $work)) {
        Remove-Item -LiteralPath $work -Recurse -Force
    }
}
