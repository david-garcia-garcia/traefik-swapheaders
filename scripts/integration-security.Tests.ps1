# Ways to avoid the rules, tested through Traefik. The rules are in dynamic/security.yml.

BeforeAll {
    . (Join-Path $PSScriptRoot "RulesRequest.ps1")
    $login = "Authorization: Basic dGVzdDp0ZXN0"

    # Sends a request and returns the lines of the headers and of the trailers, without the body
    function Get-HeadersAndTrailers([string]$Path) {
        $httpPort = $env:TEST_HTTP_PORT ? $env:TEST_HTTP_PORT : 8000
        $body = New-TemporaryFile
        $lines = curl -s --http1.1 --max-time 15 -D - -o $body.FullName "http://localhost:$httpPort$Path"
        $LASTEXITCODE | Should -BeExactly 0
        Remove-Item $body
        $end = [array]::IndexOf($lines, "")
        return @{ Headers = $lines[0..($end - 1)]; Trailers = @($lines | Select-Object -Skip ($end + 1) | Where-Object { $_ }) }
    }
}

Describe "Names with another case, written by other middlewares" {

    It "delete removes the header of basicAuth" {
        $result = Send-RulesRequest -Path "/safe/auth-delete" -Headers $login
        $result.Status | Should -BeExactly 200
        $result.Backend["x-webauth-user"] | Should -BeNullOrEmpty
        (Get-RulesLogEntry $result.Id)["request_X-WebAuth-User"] | Should -BeNullOrEmpty
    }

    It "onlyIfMissing finds the header of basicAuth" {
        $result = Send-RulesRequest -Path "/safe/auth-missing" -Headers $login
        $result.Backend["x-webauth-user"] | Should -BeExactly @("test")
    }

    It "a header that no rule uses is kept" {
        $result = Send-RulesRequest -Path "/safe/auth-other" -Headers $login
        $result.Backend["x-webauth-user"] | Should -BeExactly @("test")
        $result.Backend["x-tenant"] | Should -BeExactly @("trusted")
    }
}

Describe "Headers that the service sends after the body" {

    It "<Name> trailers get the rules" -ForEach @(
        @{ Name = "announced"; Query = "" }
        @{ Name = "unannounced"; Query = "&unannounced=1" }
    ) {
        $id = [guid]::NewGuid().ToString()
        $result = Get-HeadersAndTrailers "/safe/trailers?id=$id&trailer=X-App-User:42&trailer=X-Token:secret&trailer=X-Kept:1$Query"
        $result.Headers | Should -Contain "X-Added: 1"
        $result.Trailers | Sort-Object | Should -BeExactly @("X-Kept: 1", "X-Token: ***")
        (Get-RulesLogEntry $id)["request_X-App-User"] | Should -BeNullOrEmpty
    }
}

Describe "Clients that try to avoid the request rules" {

    It "cannot change or remove a header that a rule sets" -ForEach @(
        @{ Sent = @("X-Tenant: forged", "x-tenant: again") }
        @{ Sent = @("Connection: close, X-Tenant") }
    ) {
        $result = Send-RulesRequest -Path "/safe/set" -Headers $Sent
        $result.Backend["x-tenant"] | Should -BeExactly @("trusted")
    }

    It "cannot use an underscore when the regex includes it" {
        $result = Send-RulesRequest -Path "/safe/underscore" -Headers "X-Tenant: forged", "X_Tenant: forged"
        $result.Backend["x-tenant"] | Should -BeNullOrEmpty
        $result.Backend["x_tenant"] | Should -BeNullOrEmpty
    }
}
