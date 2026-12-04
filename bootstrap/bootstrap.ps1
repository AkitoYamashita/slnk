# 導入先：各setupへ明示的に渡す。
$TaskInstallDir = "$HOME/bin"
$MakersInstallDir = "$HOME/bin"
$JqInstallDir = "$HOME/bin"
$YqInstallDir = "$HOME/bin"
$MiseInstallDir = "$HOME/bin"
$ErrorActionPreference = 'Stop'
Write-Host "task: $TaskInstallDir`nmakers: $MakersInstallDir`njq: $JqInstallDir`nyq: $YqInstallDir`nmise: $MiseInstallDir"
foreach ($directory in @($TaskInstallDir, $MakersInstallDir, $JqInstallDir, $YqInstallDir, $MiseInstallDir)) {
    [IO.Directory]::CreateDirectory($directory) | Out-Null
}
& "$PSScriptRoot/setup_jq.ps1" -InstallDir $JqInstallDir
& "$PSScriptRoot/setup_task.ps1" -InstallDir $TaskInstallDir
& "$PSScriptRoot/setup_makers.ps1" -InstallDir $MakersInstallDir
& "$PSScriptRoot/setup_yq.ps1" -InstallDir $YqInstallDir
& "$PSScriptRoot/setup_mise.ps1" -InstallDir $MiseInstallDir
Write-Host "[ok] complete; PATH unchanged. You may remove: $PSScriptRoot"