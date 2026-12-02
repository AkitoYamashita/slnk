# 配置先の既定値は ~/bin。例: .\setup_slnk.ps1 -InstallDir 'D:\tools\bin' -Version 'latest'
# 既存バイナリは保持する。ユーザーPATHへの追加はy/Nで確認し、昇格はしない。
param(
    [string]$InstallDir = (Join-Path $HOME 'bin'),
    [string]$Version = 'latest',
    [ValidatePattern('^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$')]
    [string]$Repository = 'AkitoYamashita/slnk',
    [ValidateSet('Ask', 'Yes', 'No')]
    [string]$AddToPath = 'Ask'
)
$ErrorActionPreference = 'Stop'
$destination = Join-Path ([IO.Path]::GetFullPath($InstallDir)) 'slnk.exe'

# 環境変数・引用符・末尾の区切り・大文字小文字の違いを吸収して重複登録を避ける。
function Test-SlnkPathEntry([string]$Value, [string]$Directory) {
    foreach ($part in ($Value -split ';')) {
        if ([string]::IsNullOrWhiteSpace($part)) { continue }
        try {
            $expanded = [Environment]::ExpandEnvironmentVariables($part.Trim().Trim('"'))
            $normalized = [IO.Path]::GetFullPath($expanded).TrimEnd('\', '/')
            if ($normalized -ieq $Directory.TrimEnd('\', '/')) { return $true }
        } catch { continue }
    }
    return $false
}

function Update-SlnkUserPath([string]$Directory) {
    if ($AddToPath -eq 'No') { Write-Host '[SKIP] PATH was not modified.'; return }
    $Directory = [IO.Path]::GetFullPath($Directory)
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (-not (Test-SlnkPathEntry $userPath $Directory)) {
        $confirmed = $AddToPath -eq 'Yes'
        if (-not $confirmed) {
            try { $answer = Read-Host "Add '$Directory' to your user PATH? [y/N]" }
            catch { $answer = '' }
            $confirmed = $answer -match '^\s*(y|yes)\s*$'
        }
        if (-not $confirmed) { Write-Host '[SKIP] PATH was not modified.'; return }
        # 確認中に他の処理が変更したPATHを失わないよう、保存直前に再取得する。
        $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
        if (-not (Test-SlnkPathEntry $userPath $Directory)) {
            $separator = if ([string]::IsNullOrEmpty($userPath) -or $userPath.EndsWith(';')) { '' } else { ';' }
            $updated = "$userPath$separator$Directory"
            [Environment]::SetEnvironmentVariable('Path', $updated, 'User')
            Write-Host "[ok] added to user PATH: $Directory"
        }
    } else { Write-Host "[SKIP] user PATH already contains: $Directory" }
    # このPowerShellには即時反映する。親のGit Bashや他のアプリは再起動が必要。
    if (-not (Test-SlnkPathEntry $env:Path $Directory)) {
        $separator = if ([string]::IsNullOrEmpty($env:Path) -or $env:Path.EndsWith(';')) { '' } else { ';' }
        $env:Path = "$env:Path$separator$Directory"
    }
    Write-Host '[info] Current PowerShell PATH refreshed. Restart other terminals/VSCode and any parent shell to update their PATH.'
}

function Install-Slnk {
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
    $name = "slnk-v$Version-windows-x64"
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
        # 上書き禁止。確認後に別プロセスが配置した場合も保持する。
        [IO.File]::Copy($binary, $destination, $false)
        Write-Host "[ok] installed: $destination"

    } finally {
        $parent = [IO.Path]::GetFullPath([IO.Path]::GetTempPath()).TrimEnd('\','/')
        $resolved = [IO.Path]::GetFullPath($tmp)
        if ([IO.Path]::GetDirectoryName($resolved).TrimEnd('\','/') -ne $parent -or
            [IO.Path]::GetFileName($resolved) -notmatch '^slnk-setup-[0-9a-f]{32}$') { throw 'Unsafe cleanup path' }
        Remove-Item -LiteralPath $resolved -Recurse -Force
    }

}
Install-Slnk
# バイナリ導入をSKIPした場合も、実際に使う配置先のPATH設定を案内する。
if (Test-Path -LiteralPath $destination -PathType Leaf) {
    Update-SlnkUserPath (Split-Path -Parent $destination)
} else {
    $existing = Get-Command slnk -CommandType Application -ErrorAction SilentlyContinue | Select-Object -First 1
    if ($existing) { Update-SlnkUserPath (Split-Path -Parent $existing.Source) }
}