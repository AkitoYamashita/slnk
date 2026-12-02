# ネットワークと実ユーザーのbinを使わず、セットアップの振る舞いを検証する。
$ErrorActionPreference = 'Stop'
$setup = Join-Path (Split-Path -Parent $PSScriptRoot) 'setup_slnk.ps1'
# テスト用アーカイブの版もVERSIONから取得する。実際のReleaseへの通信はしない。
$fixtureVersion = [IO.File]::ReadAllText((Join-Path (Split-Path -Parent $PSScriptRoot) 'VERSION')).Trim()
$temp = Join-Path ([IO.Path]::GetTempPath()) ('slnk-setup-test-' + [guid]::NewGuid().ToString('N'))
# 永続PATHの読み書きを模擬関数へ差し替え、実レジストリには一切書き込まない。
$setupText = [IO.File]::ReadAllText($setup)
$getPath = "[Environment]::GetEnvironmentVariable('Path', 'User')"
$setPath = "[Environment]::SetEnvironmentVariable('Path', `$updated, 'User')"
if (-not $setupText.Contains($getPath) -or -not $setupText.Contains($setPath)) { throw 'PATH mock target changed' }
$setupText = $setupText.Replace($getPath, '(Get-TestUserPath)').Replace($setPath, 'Set-TestUserPath $updated')
if ($setupText.Contains('[Environment]::SetEnvironmentVariable')) { throw 'Unmocked environment write' }
$setupScript = [scriptblock]::Create($setupText)
$oldProcessPath = $env:Path
$global:SlnkSetupTestUserPath = 'C:\keep'
$global:SlnkSetupTestPathWrites = 0
$global:SlnkSetupTestPrompts = 0
$global:SlnkSetupTestAnswer = ''
function Get-TestUserPath { return $global:SlnkSetupTestUserPath }
function Set-TestUserPath($Value) { $global:SlnkSetupTestUserPath = $Value; $global:SlnkSetupTestPathWrites++ }
function Read-Host { param($Prompt) $global:SlnkSetupTestPrompts++; return $global:SlnkSetupTestAnswer }
$oldArch = $env:PROCESSOR_ARCHITECTURE
$oldArch64 = $env:PROCESSOR_ARCHITEW6432
$env:PROCESSOR_ARCHITECTURE = 'AMD64'
$env:PROCESSOR_ARCHITEW6432 = ''
$global:SlnkSetupTestDownloads = 0
$global:SlnkSetupTestBadHash = $false
$global:SlnkSetupTestOnPath = $false
function Get-Command {
    param($Name, $CommandType, $ErrorAction)
    if ($Name -eq 'slnk') {
        if ($global:SlnkSetupTestOnPath) { return [pscustomobject]@{ Source = 'existing/slnk.exe' } }
        return
    }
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
    param([switch]$UseBasicParsing, $Uri, $OutFile)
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
    & ([scriptblock]::Create((Invoke-RestMethod 'https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.ps1').TrimStart([char]0xFEFF))) -InstallDir "$temp/output"
    if ([IO.File]::ReadAllText("$temp/output/slnk.exe") -ne 'fixture') { throw 'Install failed' }
    if (@(Get-ChildItem -LiteralPath "$temp/output" -Force).Count -ne 1) { throw 'Expected only the binary in installation directory' }
    & $setupScript -InstallDir "$temp/output"
    if ($global:SlnkSetupTestDownloads -ne 2) { throw 'Existing file triggered download' }
    $global:SlnkSetupTestOnPath = $true
    & $setupScript -InstallDir "$temp/path-skip"
    if ($global:SlnkSetupTestDownloads -ne 2) { throw 'PATH command triggered download' }
    $global:SlnkSetupTestOnPath = $false
    $global:SlnkSetupTestBadHash = $true
    $failed = $false
    try { & $setupScript -InstallDir "$temp/bad" -Version $fixtureVersion } catch { $failed = $_ -match 'SHA-256 mismatch' }
    if (-not $failed -or (Test-Path "$temp/bad/slnk.exe")) { throw 'Bad checksum was not rejected' }
    if ($global:SlnkSetupTestPathWrites -ne 0 -or $env:Path -cne $oldProcessPath) { throw 'Declined PATH modification was applied' }
    $global:SlnkSetupTestBadHash = $false
    $global:SlnkSetupTestAnswer = 'y'
    & $setupScript -InstallDir "$temp/output"
    $directory = [IO.Path]::GetFullPath("$temp/output")
    if ($global:SlnkSetupTestPathWrites -ne 1 -or $global:SlnkSetupTestUserPath -cne "C:\keep;$directory") { throw 'User PATH addition failed' }
    if (-not ($env:Path -split ';' | Where-Object { $_ -ieq $directory })) { throw 'Current process PATH was not updated' }
    $prompts = $global:SlnkSetupTestPrompts
    # 表記違いでも再確認・重複追加しない。
    $global:SlnkSetupTestUserPath = 'C:\keep;"' + $directory.ToUpperInvariant().Replace('\','/') + '/"'
    & $setupScript -InstallDir "$temp/output"
    if ($global:SlnkSetupTestPathWrites -ne 1 -or $global:SlnkSetupTestPrompts -ne $prompts) { throw 'PATH addition was not idempotent' }
    $global:SlnkSetupTestUserPath = 'C:\keep'
    & $setupScript -InstallDir "$temp/output" -AddToPath No
    if ($global:SlnkSetupTestPathWrites -ne 1 -or $global:SlnkSetupTestPrompts -ne $prompts) { throw 'No mode prompted or wrote PATH' }
    & $setupScript -InstallDir "$temp/output" -AddToPath Yes
    if ($global:SlnkSetupTestPathWrites -ne 2 -or $global:SlnkSetupTestPrompts -ne $prompts) { throw 'Yes mode did not bypass prompt' }
    Write-Output '[ok] PowerShell installer and PATH tests'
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
