# 個別実行: .\setup_makers.ps1 -InstallDir "$HOME/bin"
param([string]$InstallDir = "$HOME/bin")
$ErrorActionPreference = 'Stop'
# スクリプトの親ディレクトリに配置したslnk.exeを使う。PATHは検索しない。
$SlnkPath = Join-Path (Split-Path $PSScriptRoot -Parent) 'slnk.exe'
if (-not (Test-Path -LiteralPath $SlnkPath -PathType Leaf)) { throw "slnk not found: $SlnkPath" }
$arch = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
if ($arch -ne 'AMD64') { throw 'Unsupported OS/architecture' }
function Invoke-Slnk {
    & $SlnkPath @args
    if ($LASTEXITCODE -ne 0) { throw "slnk failed ($LASTEXITCODE)" }
}
function Test-Present([string]$Name, [string]$Destination) {
    if (Get-Item -LiteralPath $Destination -Force -ErrorAction SilentlyContinue) {
        Write-Host "[SKIP] already exists: $Destination"; return $true
    }
    $command = Get-Command $Name -CommandType Application -ErrorAction SilentlyContinue
    if ($command) { Write-Host "[SKIP] already on PATH: $($command.Source)"; return $true }
    return $false
}
function Copy-Binary([string]$Source, [string]$Destination) {
    [IO.Directory]::CreateDirectory((Split-Path $Destination -Parent)) | Out-Null
    [IO.File]::Copy($Source, $Destination, $false)
    Write-Host "[OK] installed: $Destination"
}
function Get-Asset([string]$Repository, [string]$Pattern, [string]$Metadata) {
    Invoke-Slnk download "https://api.github.com/repos/$Repository/releases/latest" --output $Metadata | Out-Host
    $release = Get-Content -LiteralPath $Metadata -Raw | ConvertFrom-Json
    $assets = @($release.assets | Where-Object { $_.name -match $Pattern })
    if ($assets.Count -ne 1) { throw 'Expected one matching release asset' }
    return $assets[0].browser_download_url
}
$InstallDir = [IO.Path]::GetFullPath($InstallDir)
$work = Join-Path $PSScriptRoot ('.download-' + [guid]::NewGuid().ToString('N'))
[IO.Directory]::CreateDirectory($work) | Out-Null
try {
    if (-not (Test-Present 'makers.exe' "$InstallDir/makers.exe")) {
        $url = Get-Asset 'sagiegurari/cargo-make' '^cargo-make-v.*-x86_64-pc-windows-msvc\.zip$' "$work/makers.json"
        Invoke-Slnk download $url --output "$work/makers.zip"
        Invoke-Slnk extract "$work/makers.zip" --dest "$work/makers"
        $binary = @(Get-ChildItem -LiteralPath "$work/makers" -Recurse -File -Filter makers.exe)
        if ($binary.Count -ne 1) { throw 'Expected one makers binary' }
        Copy-Binary $binary[0].FullName "$InstallDir/makers.exe"
    }
} finally {
    # この実行で生成した作業ディレクトリだけを削除する。
    $resolved = [IO.Path]::GetFullPath($work)
    if ([IO.Path]::GetDirectoryName($resolved) -ne [IO.Path]::GetFullPath($PSScriptRoot) -or
        [IO.Path]::GetFileName($resolved) -notmatch '^\.download-[0-9a-f]{32}$') { throw 'Unsafe cleanup path' }
    Remove-Item -LiteralPath $resolved -Recurse -Force
}