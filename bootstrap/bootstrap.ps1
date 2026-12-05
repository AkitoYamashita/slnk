param([string]$InstallDir)
if (!$InstallDir) { $InstallDir = "$HOME/bin" }
$ErrorActionPreference = 'Stop'
$InstallDir = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($InstallDir)
[IO.Directory]::CreateDirectory($InstallDir) | Out-Null
Write-Host "Install directory: $InstallDir"

function Test-PathEntry([string]$Value, [string]$Directory) {
    foreach ($entry in ($Value -split ';')) {
        $expanded = [Environment]::ExpandEnvironmentVariables($entry.Trim('"'))
        if (!$expanded) { continue }
        try { $full = [IO.Path]::GetFullPath($expanded) } catch { continue }
        if ($full.TrimEnd('\','/') -ieq $Directory.TrimEnd('\','/')) { return $true }
    }
    return $false
}
function Add-PathEntry([string]$Directory) {
    if (Test-PathEntry $env:Path $Directory) { return }
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (!(Test-PathEntry $userPath $Directory)) {
        Write-Host "Add $Directory to your user PATH? [y/N] " -NoNewline
        if ([Console]::ReadLine() -notmatch '^\s*(y|yes)\s*$') { return }
        $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment')
        try {
            $rawPath = if ($key) { $key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames) }
        } finally { if ($key) { $key.Dispose() } }
        $newPath = (@($rawPath, $Directory) | Where-Object { $_ }) -join ';'
        [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
    }
    $env:Path += ";$Directory"
}

$homeBin = [IO.Path]::GetFullPath((Join-Path $HOME 'bin'))
$localBin = [IO.Path]::GetFullPath((Join-Path $HOME '.local/bin'))
Add-PathEntry $homeBin
Add-PathEntry $localBin
if (!(Test-PathEntry $InstallDir $homeBin) -and !(Test-PathEntry $InstallDir $localBin)) {
    Add-PathEntry $InstallDir
}
foreach ($tool in 'jq','yq','task','mise','makers') {
    & "$PSScriptRoot/setup_$tool.ps1" -InstallDir $InstallDir
}
$mise = Join-Path $InstallDir 'mise.exe'
if (!(Test-Path -LiteralPath $mise -PathType Leaf)) { $mise = (Get-Command mise -CommandType Application -ErrorAction Stop).Source }
foreach ($tool in 'dasel','micro','herdr') {
    & "$PSScriptRoot/setup_$tool.ps1" -InstallDir $InstallDir -MisePath $mise
}


# 取得したい公開リポジトリのZIP URLを追加する。不要なら配列を空にする。
$RepositoryUrls = @(
    # 'https://github.com/AkitoYamashita/slnk/archive/refs/heads/main.zip'
    # 'https://[host]/[user]/[repository]/archive/refs/heads/[branch].zip'
)
# ZIPをtmp直下へ保存し、順番に同じtmpへ展開する。
[IO.Directory]::CreateDirectory("$PSScriptRoot/tmp") | Out-Null
foreach ($url in $RepositoryUrls) {
    $repository = (($url -split '/archive/', 2)[0] -split '/')[-1]
    $archive = "$PSScriptRoot/tmp/$repository.zip"
    & "$PSScriptRoot/../slnk.exe" download $url --output $archive
    if ($LASTEXITCODE -ne 0) { throw 'Repository download failed' }
    & "$PSScriptRoot/../slnk.exe" extract $archive --dest "$PSScriptRoot/tmp"
    if ($LASTEXITCODE -ne 0) { throw 'Repository extraction failed' }
}

Write-Host "[COMPLETE] You may remove: $PSScriptRoot"
