# 各ターゲットのビルド後に実行する。実行場所によらずこのプロジェクト内に配布物を作る。
param(
    [Parameter(Mandatory = $true)]
    [ValidatePattern('^[a-zA-Z0-9_-]+$')]
    [string]$Target,
    [string]$Tag = ''
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$utf8 = New-Object System.Text.UTF8Encoding($false)
Push-Location $root
try {
    $raw = & cargo +stable metadata --locked --format-version 1 --filter-platform $Target
    if ($LASTEXITCODE -ne 0) { throw 'cargo metadata failed' }
    $metadata = ($raw -join "`n") | ConvertFrom-Json
    $package = $metadata.packages | Where-Object { $_.id -eq $metadata.resolve.root }
    if (-not $package -or $package.name -ne 'slnk') { throw 'Expected standalone slnk package' }
    $version = $package.version
    if ($version -notmatch '^\d+\.\d+\.\d+([+-][a-zA-Z0-9.+-]+)?$') { throw 'Invalid package version' }
    if ($Tag -and $Tag -cne "v$version") { throw "Tag must match Cargo.toml: v$version" }
    $binaryName = if ($Target -match 'windows') { 'slnk.exe' } else { 'slnk' }
    $binary = Join-Path $metadata.target_directory "$Target/release/$binaryName"
    if (-not (Test-Path -LiteralPath $binary -PathType Leaf)) { throw "Build first: $binary" }
    $dist = Join-Path $root 'dist'
    [IO.Directory]::CreateDirectory($dist) | Out-Null
    $stage = Join-Path $dist ('.stage-' + [guid]::NewGuid().ToString('N'))
    $platform = switch ($Target) {
        'x86_64-pc-windows-msvc' { 'windows-x64' }
        'x86_64-pc-windows-gnu' { 'windows-x64' }
        'x86_64-unknown-linux-gnu' { 'linux-x64' }
        'x86_64-apple-darwin' { 'mac-intel' }
        'aarch64-apple-darwin' { 'mac-apple-silicon' }
        default { throw "Unsupported release target: $Target" }
    }
    $name = "slnk-v$version-$platform"
    $bundle = Join-Path $stage $name
    [IO.Directory]::CreateDirectory($bundle) | Out-Null
    try {
        Copy-Item -LiteralPath $binary -Destination $bundle
        foreach ($file in @('LICENSE', 'README.md')) {
            Copy-Item -LiteralPath (Join-Path $root $file) -Destination $bundle
        }
        Copy-Item -LiteralPath (Join-Path $root 'examples') -Destination $bundle -Recurse
        # 対象バイナリの通常依存とビルド依存をたどり、テスト専用の依存は配布対象から除く。
        $needed = New-Object 'System.Collections.Generic.HashSet[string]'
        $pending = New-Object 'System.Collections.Generic.Stack[string]'
        $pending.Push($package.id)
        while ($pending.Count -gt 0) {
            $id = $pending.Pop()
            if (-not $needed.Add($id)) { continue }
            $node = $metadata.resolve.nodes | Where-Object { $_.id -eq $id }
            foreach ($edge in $node.deps) {
                if (@($edge.dep_kinds | Where-Object { $_.kind -ne 'dev' }).Count -gt 0) {
                    $pending.Push($edge.pkg)
                }
            }
        }
        $notices = New-Object System.Text.StringBuilder
        [void]$notices.AppendLine('Third-party Rust crates (runtime and build dependencies for this target)')
        foreach ($dependency in ($metadata.packages | Where-Object { $_.id -ne $package.id -and $needed.Contains($_.id) } | Sort-Object name,version)) {
            $directory = Split-Path -Parent $dependency.manifest_path
            $licenses = @(Get-ChildItem -LiteralPath $directory -Recurse -File | Where-Object {
                $_.Name -match '^(LICENSE|LICENCE|COPYING|COPYRIGHT|NOTICE)([._-].*)?$'
            } | Sort-Object FullName)
            if ($dependency.license_file) {
                $licenses += Get-Item -LiteralPath (Join-Path $directory $dependency.license_file)
            }
            $licenses = @($licenses | Sort-Object FullName -Unique)
            if ($licenses.Count -eq 0) { throw "Missing license text for $($dependency.name)" }
            [void]$notices.AppendLine("`n=== $($dependency.name) $($dependency.version) ===")
            [void]$notices.AppendLine("SPDX: $($dependency.license)")
            foreach ($file in $licenses) {
                [void]$notices.AppendLine("--- $($file.Name) ---")
                [void]$notices.AppendLine([IO.File]::ReadAllText($file.FullName))
            }
        }
        [IO.File]::WriteAllText((Join-Path $bundle 'THIRD_PARTY_LICENSES.txt'), $notices.ToString(), $utf8)
        # 静的リンクされるRust標準ライブラリについても、ツールチェーン付属の通知を含める。
        $sysroot = & rustc +stable --print sysroot
        if ($LASTEXITCODE -ne 0) { throw 'Cannot locate Rust notices' }
        $rustDocs = Join-Path $sysroot 'share/doc/rust'
        $rustNotice = Join-Path $rustDocs 'COPYRIGHT-library.html'
        if (-not (Test-Path -LiteralPath $rustNotice)) { $rustNotice = Join-Path $rustDocs 'COPYRIGHT.html' }
        if (-not (Test-Path -LiteralPath $rustNotice)) { throw 'Rust copyright notice is missing' }
        Copy-Item -LiteralPath $rustNotice -Destination (Join-Path $bundle 'RUST_COPYRIGHT.html')
        Copy-Item -LiteralPath (Join-Path $rustDocs 'licenses') -Destination (Join-Path $bundle 'rust-licenses') -Recurse
        if ($Target -match 'windows') {
            $archive = Join-Path $dist "$name.zip"
            Compress-Archive -LiteralPath $bundle -DestinationPath $archive -Force
        } else {
            $archive = Join-Path $dist "$name.tar.gz"
            & tar -czf $archive -C $stage $name
            if ($LASTEXITCODE -ne 0) { throw 'tar failed' }
        }
        $hash = (Get-FileHash -LiteralPath $archive -Algorithm SHA256).Hash.ToLowerInvariant()
        [IO.File]::WriteAllText("$archive.sha256", "$hash  $([IO.Path]::GetFileName($archive))`n", $utf8)
        Write-Output "[ok] $archive"
    } finally {
        # 削除対象が今回作ったdist直下の一時ディレクトリであることを確認する。
        $resolved = [IO.Path]::GetFullPath($stage)
        if ([IO.Path]::GetDirectoryName($resolved) -ne [IO.Path]::GetFullPath($dist) -or
            [IO.Path]::GetFileName($resolved) -notmatch '^\.stage-[0-9a-f]{32}$') {
            throw 'Refusing unsafe staging cleanup'
        }
        Remove-Item -LiteralPath $resolved -Recurse -Force
    }
} finally {
    Pop-Location
}
