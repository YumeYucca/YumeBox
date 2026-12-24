# For an ephemeral Windows release runner only. Keep the PFX out of build tools and command lines.
$ErrorActionPreference = 'Stop'
if (!$env:WINDOWS_PFX_BASE64 -or !$env:WINDOWS_PFX_PASSWORD) { throw 'Missing Windows signing credentials' }
if ($env:TARGET -notin 'windows-amd64','windows-arm64') { throw 'Invalid Windows target' }
$tool = Get-ChildItem 'C:\Program Files (x86)\Windows Kits\10\bin\*\x64\signtool.exe' |
    Sort-Object { [version]$_.Directory.Parent.Name } -Descending | Select-Object -First 1
if (!$tool) { throw 'SignTool is required' }
$env:PATH = "$($tool.DirectoryName);$env:PATH"
$pfx = Join-Path $env:RUNNER_TEMP "$(New-Guid).pfx"
try {
    [IO.File]::WriteAllBytes($pfx, [Convert]::FromBase64String($env:WINDOWS_PFX_BASE64))
    $password = ConvertTo-SecureString $env:WINDOWS_PFX_PASSWORD -AsPlainText -Force
    $env:WINDOWS_PFX_BASE64 = $env:WINDOWS_PFX_PASSWORD = $null
    $cert = Import-PfxCertificate -FilePath $pfx -Password $password -CertStoreLocation Cert:\CurrentUser\My -ErrorAction Stop |
        Where-Object HasPrivateKey
    if (@($cert).Count -ne 1) { throw 'Expected one signing key' }
    $env:YUME_SIGNER = $cert.Thumbprint
    python scripts/desktop/native.py --sign-windows ($env:TARGET.Split('-')[1])
    if ($LASTEXITCODE) { throw 'Windows signing failed' }
} finally {
    if (Test-Path -LiteralPath $pfx) { Remove-Item -LiteralPath $pfx }
    foreach ($item in $cert) { Remove-Item -LiteralPath "Cert:\CurrentUser\My\$($item.Thumbprint)" -DeleteKey }
}
