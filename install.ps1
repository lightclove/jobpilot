$ErrorActionPreference = 'Stop'
$manifest = Get-Content "$PSScriptRoot/extension/manifest.json" -Raw | ConvertFrom-Json
$hash = [Security.Cryptography.SHA256]::Create().ComputeHash([Convert]::FromBase64String($manifest.key))
$id = -join ($hash[0..15] | ForEach-Object { [char](97 + ($_ -shr 4)); [char](97 + ($_ -band 15)) })
$exe = (Resolve-Path "$PSScriptRoot/jobpilot.exe").Path
$hostFile = "$PSScriptRoot/host.json"
$config = @{ name='local.jobpilot';description='JobPilot';path=$exe;type='stdio';allowed_origins=@("chrome-extension://$id/") }
[IO.File]::WriteAllText($hostFile, ($config | ConvertTo-Json), [Text.UTF8Encoding]::new($false))
$key = 'HKCU:\Software\Google\Chrome\NativeMessagingHosts\local.jobpilot'
if ((Test-Path $key) -and ((Get-Item $key).GetValue('') -ne $hostFile)) {throw 'Host name already registered'}
New-Item -Path $key -Force | Out-Null
Set-Item -Path $key -Value $hostFile
Write-Output "Chrome extension ID $id"
