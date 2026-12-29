#Requires -Version 5.1

# Bind parameters in a child scope so a piped invocation also uses normal parameter binding.
& {
    [CmdletBinding(DefaultParameterSetName = 'Windows')]
    param(
        [switch]$Nightly,
        [switch]$VerifyOnly,
        [Parameter(Mandatory, ParameterSetName = 'Android')][switch]$Android,
        [Parameter(Mandatory, ParameterSetName = 'Web')][ValidateNotNullOrEmpty()][string]$Web
    )

    $ErrorActionPreference = 'Stop'
    $ProgressPreference = 'SilentlyContinue'
    $api = 'https://update.yumebox.yumeyuka.moe/api/downloads?output=tsv'

    # A parent process can pass PowerShell 7's module path to Windows PowerShell 5.1.
    if ($PSVersionTable.PSEdition -eq 'Desktop') {
        Import-Module "$PSHOME\Modules\Microsoft.PowerShell.Utility" -Scope Local -Function Get-FileHash
        if ($Web -and !$VerifyOnly) {
            Import-Module "$PSHOME\Modules\Microsoft.PowerShell.Archive" -Scope Local -Function Expand-Archive
        }
    }

    function Get-VerifiedFile([string]$Target, [string]$Selector) {
        $channel = if ($Nightly) { 'nightly' } else { 'stable' }
        while ($true) {
            try {
                $response = Invoke-WebRequest -UseBasicParsing -Uri "$api&channel=$channel&$Selector"
                break
            } catch {
                if ($_.Exception.Response.StatusCode -ne 404) {
                    throw "Cannot query $channel downloads for ${Target}: $_"
                }
                if ($channel -eq 'nightly') { throw "No Nightly build available for $Target." }
                $missing = "No stable release available for $Target."
                if ($VerifyOnly -or [Console]::IsInputRedirected -or [Environment]::GetCommandLineArgs() -contains '-NonInteractive') {
                    throw "$missing Use -Nightly to select a preview build."
                }
                if ((Read-Host "$missing Install a Nightly preview instead? [y/N]") -notin 'y','yes') {
                    throw 'Installation cancelled.'
                }
                $channel = 'nightly'
            }
        }
        $row = $response.Content
        if ($row -is [byte[]]) { $row = [Text.Encoding]::UTF8.GetString($row) }
        $entry = [regex]::Match($row, '\A([A-Za-z0-9][A-Za-z0-9._-]*)\t(https://[A-Za-z0-9.-]+/[!-~]+)\t([a-f0-9]{64})\r?\n\z')
        $name = $entry.Groups[1].Value
        if (!$entry.Success -or $name.EndsWith('.') -or $name -match '^(CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9])(\.|$)') {
            throw "Invalid $channel download response for $Target."
        }
        $file = Join-Path $work $name
        Write-Host "Downloading $channel build: $name"
        Invoke-WebRequest -UseBasicParsing -Uri $entry.Groups[2].Value -OutFile $file
        if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $entry.Groups[3].Value) {
            throw "SHA-256 mismatch: $name"
        }
        Write-Host "SHA-256 OK: $name"
        return $file
    }

    if ($Android) {
        if (!$VerifyOnly) {
            $adb = (Get-Command adb.exe -CommandType Application -ErrorAction SilentlyContinue).Source
            if (!$adb) { throw 'Install Android platform-tools (adb) first' }
            $serial = & $adb get-serialno
            if ($LASTEXITCODE -ne 0 -or !$serial -or $serial -eq 'unknown') {
                throw 'Connect one authorized Android device or set ANDROID_SERIAL'
            }
            $abis = & $adb -s $serial shell getprop ro.product.cpu.abilist64
            if ($LASTEXITCODE -ne 0) { throw 'Cannot detect Android device architecture' }
            if ('arm64-v8a' -notin ($abis -split ',')) { throw 'YumeBox for Android requires arm64-v8a' }
        }
    } elseif ($Web) {
        if (!$VerifyOnly -and (Test-Path -LiteralPath $Web)) { throw "Choose a new directory: $Web" }
    } else {
        if ([Environment]::OSVersion.Platform -ne [PlatformID]::Win32NT) {
            throw 'Windows is required; use install.sh on macOS or Linux'
        }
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
        if ($Android) {
            $file = Get-VerifiedFile 'Android ARM64' 'platform=android&arch=arm64&format=apk'
            if (!$VerifyOnly) {
                & $adb -s $serial install -r $file
                if ($LASTEXITCODE -ne 0) { throw "adb install failed ($LASTEXITCODE)" }
            }
        } elseif ($Web) {
            $file = Get-VerifiedFile 'Web' 'platform=web&format=zip'
            if (!$VerifyOnly) {
                $directory = (New-Item -ItemType Directory -Path $Web).FullName
                Expand-Archive -LiteralPath $file -DestinationPath $directory
                Write-Host "Web root: $directory"
            }
        } else {
            $file = Get-VerifiedFile "Windows $native" "platform=windows&arch=$arch&format=exe"
            if (!$VerifyOnly) {
                Write-Host 'Installing YumeBox for the current user...'
                $process = Start-Process -FilePath $file -ArgumentList '/S /CurrentUser' -Wait -PassThru
                if ($process.ExitCode -ne 0) { throw "Setup failed ($($process.ExitCode))" }
                Write-Host 'YumeBox installed for the current user.'
            }
        }
    } finally {
        Remove-Item -LiteralPath $work -Recurse -Force
    }
} @args
