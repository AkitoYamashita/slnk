# 個別実行: .\setup_python.ps1 -InstallDir "$HOME/bin"
param([string]$InstallDir = "$HOME/bin", [string]$PythonSeries = '3.13')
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
    Write-Host "[ok] installed: $Destination"
}
function Get-Asset([string]$Repository, [string]$Pattern, [string]$Metadata) {
    Invoke-Slnk download "https://api.github.com/repos/$Repository/releases/latest" --output $Metadata | Out-Host
    $release = Get-Content -LiteralPath $Metadata -Raw | ConvertFrom-Json
    $assets = @($release.assets | Where-Object { $_.name -match $Pattern })
    if ($assets.Count -ne 1) { throw 'Expected one matching release asset' }
    return $assets[0].browser_download_url
}
$InstallDir = [IO.Path]::GetFullPath($InstallDir)
# ランタイム一式は配置先/pythonへ置く。
$PythonInstallDir = Join-Path $InstallDir 'python'
$work = Join-Path $PSScriptRoot ('.download-' + [guid]::NewGuid().ToString('N'))
[IO.Directory]::CreateDirectory($work) | Out-Null
try {
    # WindowsAppsのpython.exeエイリアスはランタイムではないのでSKIP判定から除外する。
    $python = Get-Command python.exe -CommandType Application -ErrorAction SilentlyContinue
    if (Get-Item -LiteralPath $PythonInstallDir -Force -ErrorAction SilentlyContinue) {
        Write-Host "[SKIP] already exists: $PythonInstallDir"
    } elseif ($python -and $python.Source -notmatch '[\\/]WindowsApps[\\/]') {
        Write-Host "[SKIP] already on PATH: $($python.Source)"
    } else {
        $pattern = '^cpython-' + [regex]::Escape($PythonSeries) + '\.[0-9]+\+[^-]+-x86_64-pc-windows-msvc-install_only\.tar\.gz$'
        $url = Get-Asset 'astral-sh/python-build-standalone' $pattern "$work/python.json"
        Invoke-Slnk download $url --output "$work/python.tar.gz"
        Invoke-Slnk extract "$work/python.tar.gz" --dest "$work/python"
        if (-not (Test-Path -LiteralPath "$work/python/python/python.exe" -PathType Leaf)) { throw 'Python runtime missing' }
        # 同じボリュームに一時配置してから、既存宛先を置換しないMoveで確定する。
        $parent = Split-Path $PythonInstallDir -Parent
        [IO.Directory]::CreateDirectory($parent) | Out-Null
        $stage = Join-Path $parent ('.slnk-python-' + [guid]::NewGuid().ToString('N'))
        try {
            Copy-Item -LiteralPath "$work/python/python" -Destination $stage -Recurse
            [IO.Directory]::Move($stage, $PythonInstallDir)
        } finally {
            if (Test-Path -LiteralPath $stage) { Remove-Item -LiteralPath $stage -Recurse -Force }
        }
        Write-Host "[ok] installed: $PythonInstallDir"
    }
} finally {
    # この実行で生成した作業ディレクトリだけを削除する。
    $resolved = [IO.Path]::GetFullPath($work)
    if ([IO.Path]::GetDirectoryName($resolved) -ne [IO.Path]::GetFullPath($PSScriptRoot) -or
        [IO.Path]::GetFileName($resolved) -notmatch '^\.download-[0-9a-f]{32}$') { throw 'Unsafe cleanup path' }
    Remove-Item -LiteralPath $resolved -Recurse -Force
}