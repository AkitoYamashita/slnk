param([string]$InstallDir = "$HOME/bin")
$ErrorActionPreference = 'Stop'
$InstallDir = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($InstallDir)
[IO.Directory]::CreateDirectory($InstallDir) | Out-Null
Write-Host "Install directory: $InstallDir"

function Test-PathEntry([string]$Value) {
    foreach ($entry in ($Value -split ';')) {
        $expanded = [Environment]::ExpandEnvironmentVariables($entry.Trim('"'))
        if (!$expanded) { continue }
        try { $full = [IO.Path]::GetFullPath($expanded) } catch { continue }
        if ($full.TrimEnd('\','/') -ieq $InstallDir.TrimEnd('\','/')) { return $true }
    }
    return $false
}
if (!(Test-PathEntry $env:Path)) {
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if (Test-PathEntry $userPath) {
        $env:Path += ";$InstallDir"
    } else {
        Write-Host "Add $InstallDir to your user PATH? [y/N] " -NoNewline
        $answer = [Console]::ReadLine()
        if ($answer -match '^\s*(y|yes)\s*$') {
            $key = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment')
            try {
                $rawPath = if ($key) { $key.GetValue('Path', '', [Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames) }
            } finally { if ($key) { $key.Dispose() } }
            $newPath = (@($rawPath, $InstallDir) | Where-Object { $_ }) -join ';'
            [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
            $env:Path += ";$InstallDir"
        }
    }
}
foreach ($tool in 'jq','yq','task','mise','makers') {
    & "$PSScriptRoot/setup_$tool.ps1" -InstallDir $InstallDir
}
$mise = Join-Path $InstallDir 'mise.exe'
if (!(Test-Path -LiteralPath $mise -PathType Leaf)) { $mise = (Get-Command mise -CommandType Application -ErrorAction Stop).Source }
foreach ($tool in 'dasel','micro') {
    & "$PSScriptRoot/setup_$tool.ps1" -InstallDir $InstallDir -MisePath $mise
}
Write-Host "[ok] complete. You may remove: $PSScriptRoot"
