# Functions to send a request through Traefik and see what every party gets.

# Turns header lines into a table of name -> list of values
function ConvertTo-HeaderTable([string[]]$Lines) {
    $table = @{}
    foreach ($line in $Lines) {
        $name, $value = $line -split ":\s?", 2
        $table[$name] = @($table[$name] | Where-Object { $null -ne $_ }) + $value
    }
    return $table
}

# Sends a request with curl, which shows 1xx responses and repeated headers as they are.
# Returns Status, Client (response headers), Hints (103 headers), Backend and BackendBody.
function Send-RulesRequest {
    param(
        [string]$Route,
        [string]$Path = "/rules/$Route",
        [string[]]$Headers = @(),
        [string[]]$ResponseHeaders = @(),
        [string[]]$HintHeaders = @(),
        [int]$Status = 200,
        [switch]$Abort,
        [string[]]$CurlArguments = @()
    )

    $httpPort = $env:TEST_HTTP_PORT ? $env:TEST_HTTP_PORT : 8000
    $id = [guid]::NewGuid().ToString()
    $query = @("id=$id", "status=$Status")
    if ($Abort) { $query += "abort=1" }
    $query += $ResponseHeaders | Where-Object { $_ } | ForEach-Object { "h=" + [uri]::EscapeDataString($_) }
    $query += $HintHeaders | Where-Object { $_ } | ForEach-Object { "hint=" + [uri]::EscapeDataString($_) }
    $arguments = @("-s", "-i", "--http1.1", "--max-time", "15") + $CurlArguments
    $arguments += $Headers | Where-Object { $_ } | ForEach-Object { "-H"; $_ }
    $output = (& curl @arguments "http://localhost:$httpPort${Path}?$($query -join '&')") -join "`n"
    $curlExitCode = $LASTEXITCODE

    # Header blocks come before the body: any number of 1xx ones, and the final one
    $hints = $null
    do {
        $block, $output = $output -split "\r?\n\r?\n", 2
        $lines = $block -split "\r?\n"
        if ($lines[0] -notmatch "^HTTP/1\.1 (\d{3})") { throw "No response from $Path (curl exit code $curlExitCode)" }
        $code = [int]$Matches[1]
        if ($code -eq 103) { $hints = ConvertTo-HeaderTable $lines[1..$lines.Count] }
    } while ($code -lt 200 -and $code -ne 101)

    $echo = if ($output -like "{*") { $output | ConvertFrom-Json -AsHashtable }
    return @{
        Id = $id
        CurlExitCode = $curlExitCode
        Status = $code
        Client = ConvertTo-HeaderTable $lines[1..$lines.Count]
        Hints = $hints
        Backend = $echo.headers
        BackendBody = $echo.body
    }
}

# Returns the access log entry of a request, found by its identifier
function Get-RulesLogEntry([string]$Id) {
    foreach ($attempt in 1..50) {
        $line = docker exec traefik grep -F $Id /var/log/traefik/access.log 2>$null | Select-Object -First 1
        if ($line) { return $line | ConvertFrom-Json -AsHashtable }
        Start-Sleep -Milliseconds 100
    }
    throw "No access log entry for $Id"
}

# Sends the same headers in the request and in the response, for routes whose rules exist on both
# sides: the request ones are seen by the backend and the access log, and the response ones by the client
function Send-OnBothSides([string]$Path, [string[]]$Headers) {
    $result = Send-RulesRequest -Path $Path -Headers $Headers -ResponseHeaders $Headers
    $result.Status | Should -BeExactly 200
    $result.Log = Get-RulesLogEntry $result.Id
    return $result
}

function Assert-OnBothSides($Result, [string]$Header, [string[]]$Values) {
    $Result.Backend[$Header.ToLower()] | Should -BeExactly $Values -Because "the backend gets $Header"
    $Result.Client[$Header] | Should -BeExactly $Values -Because "the client gets $Header"
    $Result.Log["request_$Header"] | Should -BeExactly ($Values ? ($Values -join ",") : $null) -Because "$Header is logged"
}
