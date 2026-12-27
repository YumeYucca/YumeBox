#Requires -Version 5.1
[CmdletBinding(DefaultParameterSetName = 'Windows')]
param(
    [switch]$Nightly,
    [switch]$VerifyOnly,
    [Parameter(Mandatory, ParameterSetName = 'Android')][switch]$Android,
    [Parameter(Mandatory, ParameterSetName = 'Web')][ValidateNotNullOrEmpty()][string]$Web
)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
$channel = if ($Nightly) { 'nightly' } else { 'stable' }
$path = if ($Nightly) { 'download/pre-release' } else { 'latest/download' }
$base = "https://github.com/YumeYucca/YumeBox/releases/$path"
$version = 'v[0-9]+\.[0-9]+\.[0-9]+'
if ($Nightly) { $version += '-n\.[0-9a-f]{8}' }

function Get-VerifiedFile([string]$Pattern, [string]$FallbackPattern) {
    $entries = [regex]::Matches($sums, "(?m)^([0-9a-f]{64})  ($Pattern)\r?$")
    if ($entries.Count -eq 0 -and $FallbackPattern) {
        $entries = [regex]::Matches($sums, "(?m)^([0-9a-f]{64})  ($FallbackPattern)\r?$")
    }
    if ($entries.Count -ne 1) { throw "Expected one $channel release asset matching $Pattern." }
    $name = $entries[0].Groups[2].Value
    $file = Join-Path $work $name
    Write-Host "Downloading $name"
    Invoke-WebRequest -UseBasicParsing -Uri "$base/$name" -OutFile $file
    if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $entries[0].Groups[1].Value) {
        throw "SHA-256 mismatch: $name"
    }
    Write-Host "SHA-256 OK: $name"
    return $file
}

if ($Android) {
    if (!$VerifyOnly) { $adb = (Get-Command adb.exe -CommandType Application).Source }
} elseif ($Web) {
    if (!$VerifyOnly -and (Test-Path -LiteralPath $Web)) { throw "Choose a new directory: $Web" }
} else {
    # Read the native OS architecture even in an emulated PowerShell process.
    $native = (Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Control\Session Manager\Environment').PROCESSOR_ARCHITECTURE
    $arch = switch ($native) {
        'AMD64' { 'amd64' }
        'ARM64' { 'arm64' }
        default { throw "Unsupported Windows architecture: $native" }
    }
}

$work = (New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) ([IO.Path]::GetRandomFileName()))).FullName
try {
    $list = Join-Path $work 'SHA256SUMS'
    try {
        Invoke-WebRequest -UseBasicParsing -Uri "$base/SHA256SUMS" -OutFile $list
    } catch {
        throw "Cannot fetch $base/SHA256SUMS. Check the network and whether the $channel release provides checksums. $_"
    }
    $sums = Get-Content -LiteralPath $list -Raw -Encoding ASCII
    if ($Android) {
        # A rolling release can retain the previous APK for in-flight updates.
        $manifest = Get-VerifiedFile 'latest\.json'
        $update = Get-Content -LiteralPath $manifest -Raw -Encoding UTF8 | ConvertFrom-Json
        $name = $update.packages[0].fileName
        if ($update.channel -ne $channel -or $name -cnotmatch "^YumeBox-android-$version\.apk$") { throw 'Invalid Android manifest' }
        $file = Get-VerifiedFile ([regex]::Escape($name))
        if (!$VerifyOnly) {
            & $adb install -r $file
            if ($LASTEXITCODE -ne 0) { throw "adb install failed ($LASTEXITCODE)" }
        }
    } elseif ($Web) {
        $file = Get-VerifiedFile "YumeBox-web-$version\.zip"
        if (!$VerifyOnly) {
            $directory = (New-Item -ItemType Directory -Path $Web).FullName
            Expand-Archive -LiteralPath $file -DestinationPath $directory
            Write-Host "Web root: $directory"
        }
    } else {
        $file = Get-VerifiedFile "YumeBox-windows-$arch-$version\.exe" "YumeBox-win-$arch-$version\.exe"
        if (!$VerifyOnly) {
            $process = Start-Process -FilePath $file -ArgumentList '/S /CurrentUser' -Wait -PassThru
            if ($process.ExitCode -ne 0) { throw "Setup failed ($($process.ExitCode))" }
            Write-Host 'YumeBox installed for the current user.'
        }
    }
} finally {
    Remove-Item -LiteralPath $work -Recurse -Force
}
