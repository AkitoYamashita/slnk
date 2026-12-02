# ネットワークと実ユーザーのbinを使わず、セットアップの振る舞いを検証する。
$ErrorActionPreference = 'Stop'
$setup = Join-Path (Split-Path -Parent $PSScriptRoot) 'setup_slnk.ps1'
$temp = Join-Path ([IO.Path]::GetTempPath()) ('slnk-setup-test-' + [guid]::NewGuid().ToString('N'))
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
        return [IO.File]::ReadAllText($setup)
    }
    return @{ tag_name = 'v0.1.0' }
}
function Invoke-WebRequest {
    param([switch]$UseBasicParsing, $Uri, $OutFile)
    $global:SlnkSetupTestDownloads++
    if ($Uri.EndsWith('.sha256')) {
        $hash = if ($global:SlnkSetupTestBadHash) { '0' * 64 } else { (Get-FileHash "$temp/source.zip").Hash }
        [IO.File]::WriteAllText($OutFile, "$hash  slnk-v0.1.0-windows-x64.zip`n")
    } else { Copy-Item "$temp/source.zip" $OutFile }
}
try {
    $bundle = "$temp/slnk-v0.1.0-windows-x64"
    [IO.Directory]::CreateDirectory("$bundle/rust-licenses") | Out-Null
    foreach ($name in @('slnk.exe','LICENSE','THIRD_PARTY_LICENSES.txt','RUST_COPYRIGHT.html','rust-licenses/MIT')) {
        [IO.File]::WriteAllText("$bundle/$name", 'fixture')
    }
    Compress-Archive $bundle "$temp/source.zip"
    & ([scriptblock]::Create((Invoke-RestMethod 'https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.ps1'))) -InstallDir "$temp/output"
    if ([IO.File]::ReadAllText("$temp/output/slnk.exe") -ne 'fixture') { throw 'Install failed' }
    if (@(Get-ChildItem -LiteralPath "$temp/output" -Force).Count -ne 1) { throw 'Expected only the binary in installation directory' }
    & $setup -InstallDir "$temp/output"
    if ($global:SlnkSetupTestDownloads -ne 2) { throw 'Existing file triggered download' }
    $global:SlnkSetupTestOnPath = $true
    & $setup -InstallDir "$temp/path-skip"
    if ($global:SlnkSetupTestDownloads -ne 2) { throw 'PATH command triggered download' }
    $global:SlnkSetupTestOnPath = $false
    $global:SlnkSetupTestBadHash = $true
    $failed = $false
    try { & $setup -InstallDir "$temp/bad" -Version 0.1.0 } catch { $failed = $_ -match 'SHA-256 mismatch' }
    if (-not $failed -or (Test-Path "$temp/bad/slnk.exe")) { throw 'Bad checksum was not rejected' }
    Write-Output '[ok] PowerShell installer tests'
} finally {
    $env:PROCESSOR_ARCHITECTURE = $oldArch
    $env:PROCESSOR_ARCHITEW6432 = $oldArch64
    $resolved = [IO.Path]::GetFullPath($temp)
    $expected = [IO.Path]::GetFullPath([IO.Path]::GetTempPath()).TrimEnd('\','/')
    if ([IO.Path]::GetDirectoryName($resolved).TrimEnd('\','/') -ne $expected -or
        [IO.Path]::GetFileName($resolved) -notmatch '^slnk-setup-test-[0-9a-f]{32}$') { throw 'Unsafe cleanup path' }
    Remove-Item -LiteralPath $resolved -Recurse -Force
}
