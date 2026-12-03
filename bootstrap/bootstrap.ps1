# 導入先：各setupへ明示的に渡す。
$TaskInstallDir = "$HOME/bin"
$MakersInstallDir = "$HOME/bin"
$JqInstallDir = "$HOME/bin"
$YqInstallDir = "$HOME/bin"
$ErrorActionPreference = 'Stop'
Write-Host "task: $TaskInstallDir`nmakers: $MakersInstallDir`njq: $JqInstallDir`nyq: $YqInstallDir"
foreach ($directory in @($TaskInstallDir, $MakersInstallDir, $JqInstallDir, $YqInstallDir)) {
    [IO.Directory]::CreateDirectory($directory) | Out-Null
}
& "$PSScriptRoot/setup_jq.ps1" -InstallDir $JqInstallDir
& "$PSScriptRoot/setup_task.ps1" -InstallDir $TaskInstallDir
& "$PSScriptRoot/setup_makers.ps1" -InstallDir $MakersInstallDir
& "$PSScriptRoot/setup_yq.ps1" -InstallDir $YqInstallDir
Write-Host "[ok] complete; PATH unchanged. You may remove: $PSScriptRoot"