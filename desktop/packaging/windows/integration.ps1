param(
    [ValidateSet('AddPath', 'RemovePath', 'Uninstall')][string]$Action,
    [ValidateSet('AllUsers', 'CurrentUser')][string]$Scope,
    [string]$Identifier
)

$ErrorActionPreference = 'Stop'
$dir = $env:YUMEBOX_INSTALL_DIR
$exe = Join-Path $dir 'YumeBox.exe'
$machine = $Scope -eq 'AllUsers'
$uninstall = "Software\Microsoft\Windows\CurrentVersion\Uninstall\$Identifier"
$hive = if ($machine) { [Microsoft.Win32.Registry]::LocalMachine } else { [Microsoft.Win32.Registry]::CurrentUser }

$pathChanged = $false

function Update-PathEntry([bool]$add) {
    # NSIS strings can truncate PATH. Preserve its registry type and unexpanded variables.
    $entry = $hive.OpenSubKey($uninstall, $true)
    $owned = $entry.GetValue('PathOwned', 0) -eq 1
    if (!$add -and !$owned) { return }
    $key = if ($machine) { 'SYSTEM\CurrentControlSet\Control\Session Manager\Environment' } else { 'Environment' }
    $environment = $hive.CreateSubKey($key)
    $original = $environment.GetValue('Path', $null, 'DoNotExpandEnvironmentNames')
    $kind = if ($null -eq $original) { 'ExpandString' } else { $environment.GetValueKind('Path') }
    if ($add) {
        if ($dir.Contains(';')) { throw 'Invalid PATH entry' }
        if ($dir -in ($original -split ';')) { return }
        $new = if ($original) { $original + ';' + $dir } else { $dir }
    } else {
        $new = (($original -split ';') -ne $dir) -join ';'
    }
    if ($new -cne [string]$original) {
        if ($new) { $environment.SetValue('Path', $new, $kind) }
        else { $environment.DeleteValue('Path', $false) }
        $script:pathChanged = $true
    }
    $entry.SetValue('PathOwned', [int]$add, 'DWord')
}

if ($Action -ne 'Uninstall') {
    Update-PathEntry ($Action -eq 'AddPath')
    if ($pathChanged) { exit 10 }
    exit 0
}

# The kernel service is a separate, machine-wide copy. Do not remove another install's service.
$other = if ($machine) { [Microsoft.Win32.Registry]::CurrentUser } else { [Microsoft.Win32.Registry]::LocalMachine }
$serviceDir = Join-Path $env:ProgramFiles 'YumeBoxService'
$service = Get-Service -Name YumeBoxService -ErrorAction SilentlyContinue
if ($service -and !$other.OpenSubKey($uninstall)) {
    $image = (Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Services\YumeBoxService').ImagePath
    $binary = Join-Path $serviceDir 'yumebox-service.exe'
    if ($image -eq ('"' + $binary + '" --service') -or $image -eq "$binary --service") {
        $root = Join-Path ([Environment]::GetFolderPath('ApplicationData')) 'YumeBox'
        if ($machine -or (Get-Content -Raw -Encoding UTF8 -LiteralPath (Join-Path $serviceDir 'service.json') | ConvertFrom-Json).userRoot -eq $root) {
            Stop-Service -InputObject $service
            $service.Dispose()
            & "$env:SystemRoot\System32\sc.exe" delete YumeBoxService
            if ($LASTEXITCODE -ne 0) { exit 1 }
            foreach ($name in 'service.json', 'yumebox-service.exe', 'mihomo-alpha.exe', 'mihomo-meta.exe') {
                $file = Join-Path $serviceDir $name
                if (Test-Path -LiteralPath $file) { Remove-Item -LiteralPath $file -Force }
            }
        }
    }
}

Update-PathEntry $false
$windows = 'Software\Microsoft\Windows\CurrentVersion'
# Get-ItemPropertyValue throws on a missing value even with SilentlyContinue
# in Windows PowerShell 5.1. Startup is optional and may already be removed.
$login = [Microsoft.Win32.Registry]::GetValue("HKEY_CURRENT_USER\$windows\Run", $Identifier, $null)
if ($login -is [string] -and $login.StartsWith(('"' + $exe + '"'), [StringComparison]::OrdinalIgnoreCase)) {
    foreach ($key in 'Explorer\StartupApproved\Run', 'Run') {
        $entry = [Microsoft.Win32.Registry]::CurrentUser.OpenSubKey("$windows\$key", $true)
        if ($entry) {
            try { $entry.DeleteValue($Identifier, $false) }
            finally { $entry.Dispose() }
        }
    }
}
$shell = New-Object -ComObject WScript.Shell
$folders = if ($machine) { 'CommonPrograms', 'CommonDesktopDirectory' } else { 'Programs', 'DesktopDirectory' }
foreach ($folder in $folders) {
    $link = Join-Path ([Environment]::GetFolderPath($folder)) 'YumeBox.lnk'
    if ((Test-Path -LiteralPath $link) -and $shell.CreateShortcut($link).TargetPath -eq $exe) {
        Remove-Item -LiteralPath $link
    }
}
if ($pathChanged) { exit 10 }
