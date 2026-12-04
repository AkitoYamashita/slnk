# READMEの共通1行をそのまま実行し、通信と導入処理は模擬する。
$ErrorActionPreference = 'Stop'
$readme = [IO.File]::ReadAllText((Join-Path (Split-Path -Parent $PSScriptRoot) 'README.md'))
$match = [regex]::Match($readme, '(?s)<!-- install-command -->\s*```text\r?\n([^\r\n]+)\r?\n```')
if (-not $match.Success) { throw 'Shared install command not found' }
$command = [scriptblock]::Create($match.Groups[1].Value)
$script:mode = 'ok'
function bash { throw 'PowerShell must not invoke Bash' }
function Invoke-RestMethod {
    param($Uri, $ErrorAction)
    if ($Uri -ne 'https://raw.githubusercontent.com/AkitoYamashita/slnk/main/setup_slnk.ps1') { throw 'Wrong URL' }
    if ($script:mode -eq 'download-fail') { throw 'mock download failure' }
    if ($script:mode -eq 'setup-fail') { return 'throw "mock setup failure"' }
    return ([string][char]0xFEFF + 'Write-Output "BOOTSTRAP_OK"')
}
$output = @(& $command)
if ($output.Count -ne 1 -or $output[0] -cne 'BOOTSTRAP_OK') { throw 'Wrong bootstrap output' }
foreach ($mode in @('download-fail', 'setup-fail')) {
    $script:mode = $mode
    $failed = $false
    try { & $command } catch { $failed = $_.Exception.Message -like 'mock * failure' }
    if (-not $failed) { throw "Failure was ignored: $mode" }
}
Write-Output '[OK] shared bootstrap: PowerShell'
