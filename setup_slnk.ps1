# 配置先の既定値は ~/bin。例: .\setup_slnk.ps1 -InstallDir 'D:\tools\bin' -Version '0.1.0'
# 既存ファイルまたはPATH上のslnkがあれば保持してSKIPする。昇格・PATH変更はしない。
param(
    [string]$InstallDir = (Join-Path $HOME 'bin'),
    [string]$Version = 'latest',
    [ValidatePattern('^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$')]
    [string]$Repository = 'AkitoYamashita/slnk'
)
$ErrorActionPreference = 'Stop'
$destination = Join-Path ([IO.Path]::GetFullPath($InstallDir)) 'slnk.exe'
if (Get-Item -LiteralPath $destination -Force -ErrorAction SilentlyContinue) {
    Write-Host "[SKIP] already exists: $destination"
    return
}
$existing = Get-Command slnk -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
if ($existing) { Write-Host "[SKIP] already on PATH: $($existing.Source)"; return }
$arch = if ($env:PROCESSOR_ARCHITEW6432) { $env:PROCESSOR_ARCHITEW6432 } else { $env:PROCESSOR_ARCHITECTURE }
if ($arch -ne 'AMD64') { throw "No Windows release for architecture: $arch" }
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
if ($Version -eq 'latest') {
    $release = Invoke-RestMethod "https://api.github.com/repos/$Repository/releases/latest"
    $Version = $release.tag_name
}
$Version = $Version -replace '^v', ''
if ($Version -notmatch '^\d+\.\d+\.\d+(-[A-Za-z0-9.-]+)?(\+[A-Za-z0-9.-]+)?$') { throw 'Invalid release version' }
$name = "slnk-$Version-x86_64-pc-windows-msvc"
$url = "https://github.com/$Repository/releases/download/v$Version/$name.zip"
$tmp = Join-Path ([IO.Path]::GetTempPath()) ('slnk-setup-' + [guid]::NewGuid().ToString('N'))
[IO.Directory]::CreateDirectory($tmp) | Out-Null
try {
    $archive = Join-Path $tmp 'release.zip'
    Invoke-WebRequest -UseBasicParsing $url -OutFile $archive
    Invoke-WebRequest -UseBasicParsing "$url.sha256" -OutFile "$archive.sha256"
    $checksum = [IO.File]::ReadAllText("$archive.sha256").Trim()
    if ($checksum -notmatch '^([0-9a-fA-F]{64})\s+\*?(.+)$') { throw 'Invalid checksum file' }
    $expected = $Matches[1]
    if ($Matches[2] -cne "$name.zip") { throw 'Unexpected checksum filename' }
    if ((Get-FileHash $archive -Algorithm SHA256).Hash -ine $expected) { throw 'SHA-256 mismatch' }
    Expand-Archive -LiteralPath $archive -DestinationPath "$tmp/extracted"
    $bundle = Join-Path "$tmp/extracted" $name
    $binary = Join-Path $bundle 'slnk.exe'
    if (-not (Test-Path -LiteralPath $binary -PathType Leaf)) { throw 'Release binary is missing' }
    $directory = Split-Path -Parent $destination
    [IO.Directory]::CreateDirectory($directory) | Out-Null
    if (Get-Item -LiteralPath $destination -Force -ErrorAction SilentlyContinue) {
        Write-Host "[SKIP] already exists: $destination"
        return
    }
    # バイナリと一緒に、配布元が同梱したライセンス通知も保持する。
    $notices = Join-Path $directory "slnk-notices/$name"
    [IO.Directory]::CreateDirectory($notices) | Out-Null
    foreach ($file in @('LICENSE', 'THIRD_PARTY_LICENSES.txt', 'RUST_COPYRIGHT.html', 'rust-licenses')) {
        Copy-Item -LiteralPath (Join-Path $bundle $file) -Destination $notices -Recurse -Force
    }
    # 上書き禁止。確認後に別プロセスが配置した場合も保持する。
    [IO.File]::Copy($binary, $destination, $false)
    Write-Host "[ok] installed: $destination"
    Write-Host '[info] Add the installation directory to PATH if needed; PATH was not modified.'
} finally {
    $parent = [IO.Path]::GetFullPath([IO.Path]::GetTempPath()).TrimEnd('\','/')
    $resolved = [IO.Path]::GetFullPath($tmp)
    if ([IO.Path]::GetDirectoryName($resolved).TrimEnd('\','/') -ne $parent -or
        [IO.Path]::GetFileName($resolved) -notmatch '^slnk-setup-[0-9a-f]{32}$') { throw 'Unsafe cleanup path' }
    Remove-Item -LiteralPath $resolved -Recurse -Force
}
