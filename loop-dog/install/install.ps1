param(
  [Parameter(Mandatory=$true)][string]$Binary,
  [string]$Workspace = (Get-Location).Path
)
$ErrorActionPreference = 'Stop'
$binaryPath = (Resolve-Path -LiteralPath $Binary).Path
$workspacePath = (Resolve-Path -LiteralPath $Workspace).Path
if (-not (Test-Path -LiteralPath $binaryPath -PathType Leaf)) { throw 'Binary must be a file.' }
$hooks = Join-Path $workspacePath '.github/hooks'
$dir = Join-Path $hooks 'loop-dog'
$config = Join-Path $hooks 'loop-dog-go.json'
if ((Test-Path -LiteralPath $dir) -or (Test-Path -LiteralPath $config)) { throw 'Loop Dog Go destination already exists; remove or back it up before installing.' }
New-Item -ItemType Directory -Path $dir -Force | Out-Null
Copy-Item -LiteralPath $binaryPath -Destination (Join-Path $dir 'loop-dog.exe')
[System.IO.File]::WriteAllText((Join-Path $dir 'config.json'), "{}`n", (New-Object System.Text.UTF8Encoding($false)))
$content = @'
{
  "version": 1,
  "hooks": {
    "preToolUse": [{"type":"command","powershell":"& ./.github/hooks/loop-dog/loop-dog.exe","timeoutSec":10}],
    "postToolUse": [{"type":"command","powershell":"& ./.github/hooks/loop-dog/loop-dog.exe","timeoutSec":10}],
    "subagentStop": [{"type":"command","powershell":"& ./.github/hooks/loop-dog/loop-dog.exe","timeoutSec":10}]
  }
}
'@
[System.IO.File]::WriteAllText($config, $content, (New-Object System.Text.UTF8Encoding($false)))
Write-Host "Installed Loop Dog in $workspacePath. Select Copilot and verify the hook in a new session."
