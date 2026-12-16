#Requires -Version 5.1
<#
.SYNOPSIS
JOTXT one-key installer for Windows.

.DESCRIPTION
Downloads the latest (or a selected) JOTXT Windows binary, installs it to
%LOCALAPPDATA%\Programs\JOTXT, adds it to the user PATH, runs the first-run
setup wizard when ~/jotxt.conf is missing, and starts JOTXT minimized to the
system tray. No console window stays open.

.EXAMPLE
Invoke-WebRequest -UseBasicParsing -Uri https://github.com/Kaiyuan/jotxt/releases/latest/download/install.ps1 -OutFile install.ps1
powershell -ExecutionPolicy Bypass -File .\install.ps1

.EXAMPLE
.\install.ps1 -Version v0.0.5 -NoStart
#>
[CmdletBinding()]
param(
    [string]$Version = $env:JOTXT_VERSION,
    [string]$Repo = $env:JOTXT_REPO,
    [string]$InstallDir = $env:JOTXT_BIN_DIR,
    [switch]$NoStart,
    [switch]$NoPath
)

$ErrorActionPreference = 'Stop'

function Write-Step([string]$Message) {
    Write-Host "JOTXT: $Message"
}

function Fail([string]$Message) {
    Write-Host "JOTXT installer: error: $Message" -ForegroundColor Red
    exit 1
}

if (-not $Repo) { $Repo = 'Kaiyuan/jotxt' }
$Repo = $Repo.Trim('/')

if (-not $InstallDir) {
    if ($env:LOCALAPPDATA) {
        $InstallDir = Join-Path $env:LOCALAPPDATA 'Programs\JOTXT'
    } elseif ($HOME) {
        $InstallDir = Join-Path $HOME 'JOTXT'
    } else {
        Fail 'cannot determine an install directory; set JOTXT_BIN_DIR'
    }
}

$arch = $env:PROCESSOR_ARCHITECTURE
if ($env:PROCESSOR_ARCHITEW6432) { $arch = $env:PROCESSOR_ARCHITEW6432 }
switch ("$arch".ToUpperInvariant()) {
    'AMD64' { $arch = 'amd64' }
    'ARM64' { $arch = 'arm64' }
    default { Fail "unsupported architecture: $arch (expected amd64 or arm64)" }
}

$artifact = "jotxt-windows-$arch.exe"
$destination = Join-Path $InstallDir 'jotxt.exe'
$urls = New-Object System.Collections.Generic.List[string]

if ($env:JOTXT_RELEASE_BASE_URL) {
    $base = $env:JOTXT_RELEASE_BASE_URL.TrimEnd('/')
    $urls.Add("$base/$artifact")
} else {
    if (-not $Version -or $Version -eq 'latest') {
        $path = "releases/latest/download/$artifact"
    } else {
        $tag = $Version
        if (-not $tag.StartsWith('v')) { $tag = "v$tag" }
        $path = "releases/download/$tag/$artifact"
    }
    $urls.Add("https://github.com/$Repo/$path")

    $mirror = $env:JOTXT_MIRROR
    if (-not $mirror) { $mirror = 'https://ghfast.top/' }
    $mirror = $mirror.TrimEnd('/') + '/'
    $urls.Add("$mirror" + "https://github.com/$Repo/$path")
}

try {
    if (-not (Test-Path -LiteralPath $InstallDir)) {
        New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    }
} catch {
    Fail "cannot create install directory $InstallDir`: $($_.Exception.Message)"
}

$tmp = Join-Path $InstallDir ('.jotxt-download-' + [Guid]::NewGuid().ToString('N') + '.exe')
$downloaded = $false
$lastError = $null
$ProgressPreference = 'SilentlyContinue'
try {
    [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12
} catch {
    # Older or newer runtimes may not expose Tls12 directly; Invoke-WebRequest
    # uses the system default in that case.
}

foreach ($url in $urls) {
    try {
        Write-Step "downloading $url"
        if (Test-Path -LiteralPath $tmp) { Remove-Item -LiteralPath $tmp -Force }
        Invoke-WebRequest -UseBasicParsing -Uri $url -OutFile $tmp -TimeoutSec 120
        if (Test-Path -LiteralPath $tmp) {
            $item = Get-Item -LiteralPath $tmp
            if ($item.Length -gt 0) {
                $downloaded = $true
                break
            }
        }
        $lastError = "downloaded file is empty"
    } catch {
        $lastError = $_.Exception.Message
        Write-Warning "download failed from ${url}: $lastError"
    }
}

if (-not $downloaded) {
    if (Test-Path -LiteralPath $tmp) { Remove-Item -LiteralPath $tmp -Force -ErrorAction SilentlyContinue }
    Fail "could not download $artifact ($lastError)"
}

try {
    if (Test-Path -LiteralPath $destination) {
        $running = Get-Process -Name 'jotxt' -ErrorAction SilentlyContinue
        if ($running) {
            Fail "JOTXT is running. Run 'jotxt stop' or exit it from the tray, then re-run the installer."
        }
        Remove-Item -LiteralPath $destination -Force
    }
    Move-Item -LiteralPath $tmp -Destination $destination -Force
    try { Unblock-File -LiteralPath $destination -ErrorAction SilentlyContinue } catch {}
} catch {
    if (Test-Path -LiteralPath $tmp) { Remove-Item -LiteralPath $tmp -Force -ErrorAction SilentlyContinue }
    Fail "cannot install $destination`: $($_.Exception.Message)"
}

Write-Step "installed $destination"

if (-not $NoPath) {
    try {
        $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
        if ($null -eq $userPath) { $userPath = '' }
        $parts = @($userPath.Split(';') | Where-Object { $_ })
        if ($parts -notcontains $InstallDir) {
            $newPath = if ($userPath.Trim()) { "$InstallDir;$userPath" } else { $InstallDir }
            [Environment]::SetEnvironmentVariable('Path', $newPath, 'User')
            $env:Path = "$InstallDir;$env:Path"
            Write-Step "added $InstallDir to your user PATH"
        }
    } catch {
        Write-Warning "could not update the user PATH: $($_.Exception.Message)"
    }
}

$configPath = $env:JOTXT_CONFIG
if (-not $configPath) { $configPath = Join-Path $HOME 'jotxt.conf' }

function Invoke-Jotxt([string[]]$Arguments) {
    $p = Start-Process -FilePath $destination -ArgumentList $Arguments -NoNewWindow -PassThru
    $p.WaitForExit()
    return $p.ExitCode
}

if ($NoStart) {
    Write-Host ''
    Write-Host "Installed JOTXT. Next steps:"
    Write-Host "  `"$destination`" init    # first-run setup (writes $configPath)"
    Write-Host "  `"$destination`" start   # start in the system tray"
    exit 0
}

try {
    if (-not (Test-Path -LiteralPath $configPath)) {
        Write-Step 'running first-run setup'
        $code = Invoke-Jotxt -Arguments @('init')
        if ($code -ne 0) { Fail "setup exited with code $code" }
    }
    Write-Step 'starting JOTXT in the system tray'
    $code = Invoke-Jotxt -Arguments @('start')
    if ($code -ne 0) { Fail "start exited with code $code" }
} catch {
    Fail $_.Exception.Message
}

Write-Host ''
Write-Host "JOTXT is ready. Configuration: $configPath"
Write-Host 'Use the desktop shortcut or system-tray icon to open it.'
Write-Host 'Commands: jotxt status | jotxt stop | jotxt init | jotxt update'
