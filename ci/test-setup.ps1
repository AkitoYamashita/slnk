# ネットワークと実ユーザーのbinを使わず、セットアップの振る舞いを検証する。
$ErrorActionPreference = 'Stop'
$setup = Join-Path (Split-Path -Parent $PSScriptRoot) 'setup_slnk.ps1'
# テスト用アーカイブの版もVERSIONから取得する。実際のReleaseへの通信はしない。
$fixtureVersion = [IO.File]::ReadAllText((Join-Path (Split-Path -Parent $PSScriptRoot) 'VERSION')).Trim()
$temp = Join-Path ([IO.Path]::GetTempPath()) ('slnk-setup-test-' + [guid]::NewGuid().ToString('N'))
$setupText = [IO.File]::ReadAllText($setup)
if ($setupText.Contains('SetEnvironmentVariable')) { throw 'Installer must not change persistent environment' }
$setupScript = [scriptblock]::Create($setupText)
$oldProcessPath = $env:Path
function Read-Host { throw 'Installer must not prompt' }
$oldArch = $env:PROCESSOR_ARCHITECTURE
$oldArch64 = $env:PROCESSOR_ARCHITEW6432
$env:PROCESSOR_ARCHITECTURE = 'AMD64'
$env:PROCESSOR_ARCHITEW6432 = ''
$global:SlnkSetupTestDownloads = 0
$global:SlnkSetupTestBadHash = $false
# PATHに別のslnkがあってもローカルへの配置を妨げない。
function Get-Command {
    param($Name, $CommandType, $ErrorAction)
    if ($Name -eq 'slnk') { return [pscustomobject]@{ Source = 'existing/slnk.exe' } }
    Microsoft.PowerShell.Core\Get-Command @PSBoundParameters
}
function Invoke-RestMethod {
    param($Uri)
    if ($Uri -eq 'https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.ps1') {
        # HTTP経由ではBOMが文字として残るため、その応答を再現する。
        return ([string][char]0xFEFF + $setupText)
    }
    return @{ tag_name = "v$fixtureVersion" }
}
function Invoke-WebRequest {
    param([switch]$UseBasicParsing, $Uri, $OutFile, $Method)
    if ($Uri.EndsWith('/releases/latest')) {
        return [pscustomobject]@{
            BaseResponse = [pscustomobject]@{
                ResponseUri = [uri]"https://github.com/AkitoYamashita/slnk/releases/tag/v$fixtureVersion"
            }
        }
    }
    $global:SlnkSetupTestDownloads++
    if ($Uri.EndsWith('.sha256')) {
        $hash = if ($global:SlnkSetupTestBadHash) { '0' * 64 } else { (Get-FileHash "$temp/source.zip").Hash }
        [IO.File]::WriteAllText($OutFile, "$hash  slnk-v${fixtureVersion}-windows-x64.zip`n")
    } else { Copy-Item "$temp/source.zip" $OutFile }
}
try {
    $bundle = "$temp/slnk-v${fixtureVersion}-windows-x64"
    [IO.Directory]::CreateDirectory("$bundle/extra-docs") | Out-Null
    foreach ($name in @('slnk.exe','LICENSE','THIRD_PARTY_LICENSES.txt','README.md','extra-docs/MIT')) {
        [IO.File]::WriteAllText("$bundle/$name", 'fixture')
    }
    Compress-Archive $bundle "$temp/source.zip"
    [IO.Directory]::CreateDirectory("$temp/output space") | Out-Null
    Push-Location "$temp/output space"
    try {
        & ([scriptblock]::Create((Invoke-RestMethod 'https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.ps1').TrimStart([char]0xFEFF)))
        if ([IO.File]::ReadAllText("$temp/output space/slnk.exe") -ne 'fixture') { throw 'Install failed' }
        if (@(Get-ChildItem -Force).Count -ne 1) { throw 'Expected only the binary' }
        & $setupScript
        if ($global:SlnkSetupTestDownloads -ne 2) { throw 'Existing file triggered download' }
    } finally { Pop-Location }
    [IO.Directory]::CreateDirectory("$temp/bad") | Out-Null
    Push-Location "$temp/bad"
    try {
        $global:SlnkSetupTestBadHash = $true
        $failed = $false
        try { & $setupScript -Version $fixtureVersion } catch { $failed = $_ -match 'SHA-256 mismatch' }
        if (-not $failed -or (Test-Path './slnk.exe')) { throw 'Bad checksum was not rejected' }
    } finally { Pop-Location }
    if ($env:Path -cne $oldProcessPath) { throw 'PATH was modified' }
    Write-Output '[OK] PowerShell installer tests'
} finally {
    $env:Path = $oldProcessPath
    $env:PROCESSOR_ARCHITECTURE = $oldArch
    $env:PROCESSOR_ARCHITEW6432 = $oldArch64
    $resolved = [IO.Path]::GetFullPath($temp)
    $expected = [IO.Path]::GetFullPath([IO.Path]::GetTempPath()).TrimEnd('\','/')
    if ([IO.Path]::GetDirectoryName($resolved).TrimEnd('\','/') -ne $expected -or
        [IO.Path]::GetFileName($resolved) -notmatch '^slnk-setup-test-[0-9a-f]{32}$') { throw 'Unsafe cleanup path' }
    Remove-Item -LiteralPath $resolved -Recurse -Force
}
