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
    $channel = if ($Nightly) { 'nightly' } else { 'stable' }
    $api = "https://update.yumebox.yumeyuka.moe/api/downloads?channel=$channel&output=tsv"

    function Get-VerifiedFile([string]$Selector) {
        try {
            $response = Invoke-WebRequest -UseBasicParsing -Uri "$api&$Selector"
        } catch {
            throw "Cannot query $channel downloads (${Selector}): $_"
        }
        $row = $response.Content
        if ($row -is [byte[]]) { $row = [Text.Encoding]::UTF8.GetString($row) }
        $entry = [regex]::Match($row, '\A([A-Za-z0-9][A-Za-z0-9._-]*)\t(https://[A-Za-z0-9.-]+/[!-~]+)\t([a-f0-9]{64})\r?\n\z')
        $name = $entry.Groups[1].Value
        if (!$entry.Success -or $name.EndsWith('.') -or $name -match '^(CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9])(\.|$)') {
            throw "Invalid $channel download response: $Selector"
        }
        $file = Join-Path $work $name
        Write-Host "Downloading $name"
        Invoke-WebRequest -UseBasicParsing -Uri $entry.Groups[2].Value -OutFile $file
        if ((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $entry.Groups[3].Value) {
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
        if ($Android) {
            $file = Get-VerifiedFile 'platform=android&arch=arm64&format=apk'
            if (!$VerifyOnly) {
                & $adb install -r $file
                if ($LASTEXITCODE -ne 0) { throw "adb install failed ($LASTEXITCODE)" }
            }
        } elseif ($Web) {
            $file = Get-VerifiedFile 'platform=web&format=zip'
            if (!$VerifyOnly) {
                $directory = (New-Item -ItemType Directory -Path $Web).FullName
                Expand-Archive -LiteralPath $file -DestinationPath $directory
                Write-Host "Web root: $directory"
            }
        } else {
            $file = Get-VerifiedFile "platform=windows&arch=$arch&format=exe"
            if (!$VerifyOnly) {
                $process = Start-Process -FilePath $file -ArgumentList '/S /CurrentUser' -Wait -PassThru
                if ($process.ExitCode -ne 0) { throw "Setup failed ($($process.ExitCode))" }
                Write-Host 'YumeBox installed for the current user.'
            }
        }
    } finally {
        Remove-Item -LiteralPath $work -Recurse -Force
    }
} @args
