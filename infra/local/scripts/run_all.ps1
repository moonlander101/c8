#!/usr/bin/env pwsh
[CmdletBinding()]
param(
    # Go executable to use when launching services. Defaults to the first of
    # `go` or a versioned `go1.x` found on PATH.
    [string]$GoBinary
)

$ErrorActionPreference = 'Stop'

function ConvertTo-SemanticVersion {
    param([string]$V)
    $parts = @($V.Split('.') | ForEach-Object { [int]$_ })
    while ($parts.Count -lt 4) { $parts += 0 }
    return [version]($parts -join '.')
}

function Resolve-GoBinary {
    $names = New-Object System.Collections.Generic.HashSet[string]
    if ($base = Get-Command go -ErrorAction SilentlyContinue) {
        [void]$names.Add([System.IO.Path]::GetFileNameWithoutExtension($base.Name))
    }
    foreach ($c in Get-Command 'go1.*' -ErrorAction SilentlyContinue) {
        $bare = [System.IO.Path]::GetFileNameWithoutExtension($c.Name)
        if ($bare -match '^go\d+(\.\d+)*$') { [void]$names.Add($bare) }
    }
    $names = @($names)
    if (-not $names) { return 'go' }

    $bestName = $null; $bestVer = $null
    foreach ($n in $names) {
        $line = & $n version 2>$null
        if ($line -match 'go(\d+\.\d+(?:\.\d+)?)') {
            try { $v = ConvertTo-SemanticVersion $matches[1] } catch { continue }
            if ($null -eq $bestVer -or $v -gt $bestVer) {
                $bestVer = $v; $bestName = $n
            }
        }
    }
    return $(if ($bestName) { $bestName } else { $names[0] })
}

if ([string]::IsNullOrWhiteSpace($GoBinary)) {
    $GoBinary = Resolve-GoBinary
}

$RootDir = (Resolve-Path (Join-Path $PSScriptRoot '../../..')).Path

# Requested service names. Some may be aliases/typos; resolution below handles fallbacks.
$RequestedServices = @('workspaces', 'chat', 'auth', 'frontend')

$script:processes = [System.Collections.Generic.List[System.Diagnostics.Process]]::new()
$script:palette = 31, 32, 33, 34, 35, 36, 91, 92, 93, 94, 95, 96, 97

function Resolve-ServiceDir {
    param([string]$Name)
    switch ($Name) {
        'workspaces'  { return 'workspace' }
        'directories' { return 'workspace' }
        default       { return $Name }
    }
}

function Get-Colorized {
    param([string]$Text)
    $color = $script:palette | Get-Random
    $esc = [char]27
    return "$esc[${color}m$Text$esc[0m"
}

if (-not ('ServiceRunner' -as [type])) {
    Add-Type -TypeDefinition @'
using System;
using System.Diagnostics;

public static class ServiceRunner
{
    // Streams a process's stdout/stderr to the console as "<prefix> <line>".
    // Handlers are compiled C# delegates (not PowerShell scriptblocks), so they
    // run on threadpool threads without needing a runspace. This avoids the
    // unhandled-exception crash that scriptblock handlers cause while the main
    // runspace is blocked in WaitForExit().
    public static Process Launch(string fileName, string arguments, string workingDirectory, string prefix)
    {
        var psi = new ProcessStartInfo
        {
            FileName = fileName,
            Arguments = arguments,
            WorkingDirectory = workingDirectory,
            UseShellExecute = false,
            RedirectStandardOutput = true,
            RedirectStandardError = true,
            CreateNoWindow = true
        };
        var proc = new Process { StartInfo = psi, EnableRaisingEvents = true };
        DataReceivedEventHandler writeLine = (s, e) =>
        {
            if (string.IsNullOrEmpty(e.Data)) return;
            try { Console.WriteLine(prefix + " " + e.Data); } catch { }
        };
        proc.OutputDataReceived += writeLine;
        proc.ErrorDataReceived += writeLine;
        proc.Start();
        proc.BeginOutputReadLine();
        proc.BeginErrorReadLine();
        return proc;
    }
}
'@
}

function New-BackgroundProcess {
    param(
        [Parameter(Mandatory)][string]$Command,
        [Parameter(Mandatory)][string]$WorkingDirectory,
        [Parameter(Mandatory)][string]$Prefix
    )

    # Route through cmd.exe so PATH + PATHEXT resolution works for versioned
    # binaries (e.g. go1.25.5) and .cmd shims (npm) alike.
    return [ServiceRunner]::Launch('cmd.exe', "/c $Command", $WorkingDirectory, $Prefix)
}

function Start-GoService {
    param([Parameter(Mandatory)][string]$RequestedName)

    $serviceDir = Resolve-ServiceDir -Name $RequestedName
    $absDir = Join-Path $RootDir $serviceDir

    if (-not (Test-Path -LiteralPath $absDir -PathType Container)) {
        Write-Host "[warn] skipping '$RequestedName': directory not found at $absDir"
        return
    }

    $mainGo = Join-Path $absDir 'cmd\main.go'
    if (-not (Test-Path -LiteralPath $mainGo -PathType Leaf)) {
        Write-Host "[warn] skipping '$RequestedName': missing cmd/main.go in $absDir"
        return
    }

    Write-Host "[info] starting '$RequestedName' from $serviceDir"
    $prefix = Get-Colorized "[$serviceDir]"
    $proc = New-BackgroundProcess -Command "$GoBinary run ./cmd/" -WorkingDirectory $absDir -Prefix $prefix
    $script:processes.Add($proc)
}

function Start-Frontend {
    $absDir = Join-Path $RootDir 'frontend'

    if (-not (Test-Path -LiteralPath $absDir -PathType Container)) {
        Write-Host "[warn] skipping 'frontend': directory not found at $absDir"
        return
    }

    $packageJson = Join-Path $absDir 'package.json'
    if (-not (Test-Path -LiteralPath $packageJson -PathType Leaf)) {
        Write-Host "[warn] skipping 'frontend': missing package.json in $absDir"
        return
    }

    Write-Host "[info] starting 'frontend' from $absDir"
    $prefix = Get-Colorized "[frontend]"
    $proc = New-BackgroundProcess -Command 'npm install --silent && npm run dev' -WorkingDirectory $absDir -Prefix $prefix
    $script:processes.Add($proc)
}

function Stop-AllServices {
    if ($script:processes.Count -eq 0) { return }

    Write-Host ''
    Write-Host '[info] stopping services...'
    foreach ($proc in $script:processes) {
        if ($null -ne $proc -and -not $proc.HasExited) {
            & taskkill /PID $proc.Id /T /F 2>$null | Out-Null
        }
    }
}

try {
    foreach ($service in $RequestedServices) {
        if ($service -eq 'frontend') {
            Start-Frontend
            continue
        }
        Start-GoService -RequestedName $service
    }

    if ($script:processes.Count -eq 0) {
        Write-Host '[error] no services were started'
        exit 1
    }

    Write-Host '[info] all requested services launched. Press Ctrl+C to stop.'

    foreach ($proc in @($script:processes)) {
        if (-not $proc.HasExited) {
            $proc.WaitForExit()
        }
    }
}
finally {
    Stop-AllServices
}
