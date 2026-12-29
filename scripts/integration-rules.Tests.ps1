# Each test sends one request through Traefik and checks what every party sees:
# the backend, the client and the access log.

BeforeDiscovery {
    $script:InvalidRules = @(
        @{ Name = "unknown-action"; Message = 'onRequest\[0\]: unknown action "remove"' }
        @{ Name = "misspelled-field"; Message = 'onRequest\[0\]: unknown fields: tarjet' }
        @{ Name = "missing-field"; Message = 'onRequest\[0\]: set needs value' }
        @{ Name = "unused-field"; Message = 'onRequest\[0\]: delete does not use value' }
        @{ Name = "two-matchers"; Message = 'onRequest\[0\]: needs either header or headerRegex' }
        @{ Name = "invalid-regex"; Message = 'onRequest\[0\]: invalid headerRegex' }
        @{ Name = "response-too-early"; Message = 'onRequest\[0\]: the response does not exist yet' }
        @{ Name = "read-only-set"; Message = 'onRequest\[0\]: originalRequest is read-only' }
        @{ Name = "late-host"; Message = 'onResponse\[0\]: changing the request Host has no effect' }
        @{ Name = "unknown-option"; Message = 'unknown options: responseHeaderToRequestRegex' }
    )
}

BeforeAll {
    $httpPort = $env:TEST_HTTP_PORT ? $env:TEST_HTTP_PORT : 8000
    $apiPort = $env:TEST_API_PORT ? $env:TEST_API_PORT : 8080
    $script:BaseUrl = "http://localhost:$httpPort"
    $script:TraefikApiUrl = "http://localhost:$apiPort"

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
            [string[]]$Headers = @(),
            [string[]]$ResponseHeaders = @(),
            [string[]]$HintHeaders = @(),
            [int]$Status = 200,
            [switch]$Abort,
            [string[]]$CurlArguments = @()
        )

        $id = [guid]::NewGuid().ToString()
        $query = @("id=$id", "status=$Status")
        if ($Abort) { $query += "abort=1" }
        $query += $ResponseHeaders | ForEach-Object { "h=" + [uri]::EscapeDataString($_) }
        $query += $HintHeaders | ForEach-Object { "hint=" + [uri]::EscapeDataString($_) }
        $arguments = @("-s", "-i", "--http1.1", "--max-time", "15") + $CurlArguments
        $arguments += $Headers | ForEach-Object { "-H"; $_ }
        $output = (& curl @arguments "$script:BaseUrl/rules/${Route}?$($query -join '&')") -join "`n"
        $curlExitCode = $LASTEXITCODE

        # Header blocks come before the body: any number of 1xx ones, and the final one
        $hints = $null
        do {
            $block, $output = $output -split "\r?\n\r?\n", 2
            $lines = $block -split "\r?\n"
            if ($lines[0] -notmatch "^HTTP/1\.1 (\d{3})") { throw "No response from $Route (curl exit code $curlExitCode)" }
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
}

Describe "Header rules" {

    Context "Actions" {
        # The same rules exist on both sides: the request ones are seen by the backend and the
        # access log, and the response ones by the client
        BeforeAll {
            function Send-OnBothSides([string]$Route, [string[]]$Headers) {
                $result = Send-RulesRequest $Route -Headers $Headers -ResponseHeaders $Headers
                $result.Status | Should -BeExactly 200
                $result.Log = Get-RulesLogEntry $result.Id
                return $result
            }

            function Assert-OnBothSides($Result, [string]$Header, [string[]]$Values) {
                $Result.Backend[$Header.ToLower()] | Should -BeExactly $Values -Because "the backend gets $Header"
                $Result.Client[$Header] | Should -BeExactly $Values -Because "the client gets $Header"
                $Result.Log["request_$Header"] | Should -BeExactly ($Values ? ($Values -join ",") : $null) -Because "$Header is logged"
            }
        }

        It "set creates, overwrites, appends and joins" {
            $result = Send-OnBothSides "set" @("X-Overwritten: sent", "X-Appended: sent", "X-Joined: sent")
            Assert-OnBothSides $result "X-New" @("created")
            Assert-OnBothSides $result "X-Overwritten" @("rule")
            Assert-OnBothSides $result "X-Appended" @("sent", "rule")
            Assert-OnBothSides $result "X-Joined" @("sent, rule")
        }

        It "set works without previous values" {
            $result = Send-OnBothSides "set" @()
            Assert-OnBothSides $result "X-Overwritten" @("rule")
            Assert-OnBothSides $result "X-Appended" @("rule")
            Assert-OnBothSides $result "X-Joined" @("rule")
        }

        It "delete removes by name and by regex, in any case" {
            $result = Send-OnBothSides "delete" @("X-Secret: 1", "x-secret: 2", "X-Internal-A: 3", "x-internal-b: 4", "X-Kept: 5", "My-X-Internal-A: 6")
            Assert-OnBothSides $result "X-Secret" $null
            Assert-OnBothSides $result "X-Internal-A" $null
            Assert-OnBothSides $result "X-Internal-B" $null
            Assert-OnBothSides $result "X-Kept" @("5")
            Assert-OnBothSides $result "My-X-Internal-A" @("6")
        }

        It "replace changes every match, with groups or with nothing" {
            $result = Send-OnBothSides "replace" @("X-Pair: X-12-Test;X-34-Prod", "X-Pair: X-5-Dev", "X-List-A: secret=1;b=2", "X-List-B: a=1", "X-Other: secret=3")
            Assert-OnBothSides $result "X-Pair" @("Y-Test-12;Y-Prod-34", "Y-Dev-5")
            Assert-OnBothSides $result "X-List-A" @("b=2")
            Assert-OnBothSides $result "X-List-B" @("a=1")
            Assert-OnBothSides $result "X-Other" @("secret=3")
        }

        It "case changes to lower and to upper case" {
            $result = Send-OnBothSides "case" @("X-Tenant: ACME-Corp", "X-Code-A: es-ES", "X-Code-B: en", "X-Other: Kept")
            Assert-OnBothSides $result "X-Tenant" @("acme-corp")
            Assert-OnBothSides $result "X-Code-A" @("ES-ES")
            Assert-OnBothSides $result "X-Code-B" @("EN")
            Assert-OnBothSides $result "X-Other" @("Kept")
        }

        It "copy and move rename, collect and join" {
            $result = Send-OnBothSides "transfer" @("X-Old: 1", "X-Old: 2", "X-Renamed: stale", "X-Source: source", "X-Part-B: b", "X-Part-A: a", "X-Joined: sent", "X-Kept: kept")
            Assert-OnBothSides $result "X-Old" $null
            Assert-OnBothSides $result "X-Renamed" @("1", "2")
            Assert-OnBothSides $result "X-Source" @("source")
            Assert-OnBothSides $result "X-Copied" @("source")
            Assert-OnBothSides $result "X-Part-A" $null
            Assert-OnBothSides $result "X-Part-B" $null
            Assert-OnBothSides $result "X-Collected" @("a", "b")
            Assert-OnBothSides $result "X-Joined" @("sent|source")
            Assert-OnBothSides $result "X-Kept" @("kept")
        }

        It "rules run in the written order" {
            $result = Send-RulesRequest "order" -ResponseHeaders "X-Step: backend"
            $result.Backend["x-step"] | Should -BeExactly "three"
            $result.Client["X-Before"] | Should -BeExactly "backend"
            $result.Client["X-Step"] | Should -BeNullOrEmpty
            $result.Client["X-After"] | Should -BeNullOrEmpty
        }
    }

    Context "Phases and header sets" {
        BeforeAll {
            $script:Sets = Send-RulesRequest "sets" -Headers "X-Copied-To-Client: 1", "X-Unlogged: 1" -ResponseHeaders "X-Copied-To-Log: 1", "X-Moved-To-Log: 1"
            $script:SetsLog = Get-RulesLogEntry $script:Sets.Id
        }

        It "<Header>: backend <Backend>, client <Client>, log <Log>" -ForEach @(
            @{ Header = "X-Early"; Backend = "1"; Client = $null; Log = "1" }
            @{ Header = "X-Late"; Backend = $null; Client = $null; Log = "1" }
            @{ Header = "X-Client"; Backend = $null; Client = "1"; Log = $null }
            @{ Header = "X-Copied-To-Log"; Backend = $null; Client = "1"; Log = "1" }
            @{ Header = "X-Moved-To-Log"; Backend = $null; Client = $null; Log = "1" }
            @{ Header = "X-Copied-To-Client"; Backend = "1"; Client = "1"; Log = "1" }
            @{ Header = "X-Unlogged"; Backend = "1"; Client = $null; Log = $null }
        ) {
            $script:Sets.Backend[$Header.ToLower()] | Should -BeExactly $Backend
            $script:Sets.Client[$Header] | Should -BeExactly $Client
            $script:SetsLog["request_$Header"] | Should -BeExactly $Log
        }

        # https://github.com/tomMoulard/htransformation/pull/127#discussion_r5066903324
        It "originalRequest keeps the values that onRequest rules deleted or changed" {
            $result = Send-RulesRequest "original" -Headers "X-Request-Id: client-id", "X-Changed: sent", "Host: client.example"
            $result.Backend["x-request-id"] | Should -BeNullOrEmpty
            $result.Backend["x-changed"] | Should -BeExactly "rule"
            $result.Backend["x-changed-before"] | Should -BeExactly "sent"
            $result.Client["X-Request-Id"] | Should -BeExactly "client-id"
            $result.Client["X-From-Request"] | Should -BeNullOrEmpty
            $result.Client["X-Changed"] | Should -BeExactly "sent"
            $result.Client["X-Host"] | Should -BeExactly "client.example"
            (Get-RulesLogEntry $result.Id)."request_X-Request-Id" | Should -BeExactly "client-id"
        }
    }

    Context "Logging response headers" {
        It "logs the backend value and hides it from the client" {
            $result = Send-RulesRequest "log-app" -Headers "X-App-User: forged" -ResponseHeaders "X-App-User: 42"
            $result.Backend["x-app-user"] | Should -BeNullOrEmpty
            $result.Client["X-App-User"] | Should -BeNullOrEmpty
            (Get-RulesLogEntry $result.Id)."request_X-App-User" | Should -BeExactly "42"
        }

        It "does not log a forged value when the backend sends none" {
            $result = Send-RulesRequest "log-app" -Headers "X-App-User: forged"
            (Get-RulesLogEntry $result.Id)."request_X-App-User" | Should -BeNullOrEmpty
        }

        It "logs the forged value without the delete rule, and warns about it at startup" {
            $result = Send-RulesRequest "log-forgeable" -Headers "X-App-User: forged"
            (Get-RulesLogEntry $result.Id)."request_X-App-User" | Should -BeExactly "forged"

            $warnings = docker logs traefik 2>&1 | Select-String "clients may forge the logged value"
            $warnings | Where-Object { $_ -match "rules-log-forgeable" -and $_ -match "onResponse\[0\]" } | Should -Not -BeNullOrEmpty
            $warnings | Where-Object { $_ -match "rules-log-app" } | Should -BeNullOrEmpty
        }
    }

    Context "Host" {
        It "<Route> sends <Expected> to the backend" -ForEach @(
            @{ Route = "host-set"; Expected = "new.example" }
            @{ Route = "host-delete"; Expected = "response-header-test-service:8082" }
            @{ Route = "host-replace"; Expected = "backend.example" }
            @{ Route = "host-case"; Expected = "CLIENT.EXAMPLE" }
            @{ Route = "host-copy"; Expected = "tenant.example" }
            @{ Route = "host-regex"; Expected = "client.example" }
        ) {
            $result = Send-RulesRequest $Route -Headers "Host: client.example", "X-Tenant-Host: tenant.example"
            $result.Status | Should -BeExactly 200
            $result.Backend["host"] | Should -BeExactly $Expected
            $log = Get-RulesLogEntry $result.Id
            $log.RequestHost | Should -BeExactly "client.example"
            $log."request_Host" | Should -BeNullOrEmpty
            if ($Route -eq "host-regex") {
                $result.Backend["x-tenant-host"] | Should -BeNullOrEmpty -Because "the regex deletes the other headers"
            }
        }

        It "can be copied to other headers" {
            (Send-RulesRequest "host-copy" -Headers "Host: client.example").Backend["x-client-host"] | Should -BeExactly "client.example"
            (Send-RulesRequest "host-set" -Headers "Host: client.example").Client["X-Host"] | Should -BeExactly "new.example"
        }
    }

    Context "Kinds of response" {
        It "hides headers from 103 Early Hints and from the final response" {
            $result = Send-RulesRequest "early-hints" -HintHeaders "Link: </a.css>; rel=preload", "X-Secret: 1", "X-App-User: hint", "X-Token: secret", "X-Token-Hint: secret" -ResponseHeaders "X-Secret: 2", "X-App-User: final", "X-Token: secret"
            $result.Status | Should -BeExactly 200
            $result.Hints["Link"] | Should -BeExactly "</a.css>; rel=preload"
            $result.Hints["X-Secret"] | Should -BeNullOrEmpty
            $result.Hints["X-App-User"] | Should -BeNullOrEmpty
            $result.Hints["X-Added"] | Should -BeNullOrEmpty
            $result.Client["X-Secret"] | Should -BeNullOrEmpty
            $result.Client["X-App-User"] | Should -BeNullOrEmpty
            $result.Client["X-Added"] | Should -BeExactly "1"
            $result.Hints["X-Token"] | Should -BeExactly "***"
            $result.Client["X-Token"] | Should -BeExactly "***"
            $log = Get-RulesLogEntry $result.Id
            $log."request_X-App-User" | Should -BeExactly "final"
            $log."request_X-Token" | Should -BeExactly "***"
            $log."request_X-Token-Hint" | Should -BeNullOrEmpty -Because "only the final response is logged"
        }

        It "applies to status <_>" -ForEach 204, 304, 404, 500 {
            $result = Send-RulesRequest "sets" -Status $_ -ResponseHeaders "X-Moved-To-Log: 1"
            $result.Status | Should -BeExactly $_
            $result.Client["X-Client"] | Should -BeExactly "1"
            $result.Client["X-Moved-To-Log"] | Should -BeNullOrEmpty
            (Get-RulesLogEntry $result.Id)."request_X-Moved-To-Log" | Should -BeExactly "1"
        }

        It "applies to the response of Traefik when the backend is down" {
            $result = Send-RulesRequest "down"
            $result.Status | Should -BeExactly 502
            $result.Client["X-Client"] | Should -BeExactly "1"
            (Get-RulesLogEntry $result.Id)."request_X-Late" | Should -BeExactly "1"
        }

        It "applies to the response of a later middleware that rejects the request" {
            $result = Send-RulesRequest "denied"
            $result.Status | Should -BeExactly 403
            $result.Client["X-Client"] | Should -BeExactly "1"
        }

        It "applies to HEAD requests" {
            $result = Send-RulesRequest "sets" -CurlArguments "--head"
            $result.Status | Should -BeExactly 200
            $result.Client["X-Client"] | Should -BeExactly "1"
        }

        It "keeps the body of POST requests" {
            $result = Send-RulesRequest "sets" -CurlArguments "--data", "some=body"
            $result.BackendBody | Should -BeExactly "some=body"
            $result.Backend["x-early"] | Should -BeExactly "1"
        }

        It "sends events to the client while the backend is still responding" {
            # The backend waits 5 seconds after the first event
            $output = & curl -s -i -N --max-time 3 "$script:BaseUrl/rules/sets?stream=1"
            $output | Should -Contain "data: first"
            $output | Should -Not -Contain "data: last"
            $output | Should -Contain "X-Client: 1"
        }

        It "lets WebSocket connections through" {
            $output = (& curl -s -i -N --http1.1 --max-time 5 -H "Connection: Upgrade" -H "Upgrade: websocket" -H "Sec-WebSocket-Version: 13" -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" "$script:BaseUrl/rules/sets") -join "`n"
            $output | Should -Match "^HTTP/1.1 101"
            $output | Should -Match "upgraded:1"
            $output | Should -Not -Match "X-Client" -Because "onResponse rules do not apply to 101, as documented"
        }

        It "logs the changes when the backend aborts the response" {
            $result = Send-RulesRequest "log-app" -Headers "X-App-User: forged" -ResponseHeaders "X-App-User: 42" -Abort
            $result.CurlExitCode | Should -Not -Be 0 -Because "the client must notice that the body is not complete"
            $result.Client["X-App-User"] | Should -BeNullOrEmpty
            (Get-RulesLogEntry $result.Id)."request_X-App-User" | Should -BeExactly "42"
        }
    }

    Context "Other middlewares" {
        It "sees the response headers of later middlewares, but not their request headers" {
            $result = Send-RulesRequest "inner"
            $result.Backend["x-other-request"] | Should -BeExactly "other"
            $result.Client["X-Seen-Request"] | Should -BeNullOrEmpty
            $result.Client["X-Seen-Original"] | Should -BeNullOrEmpty
            $result.Client["X-Seen-Response"] | Should -BeExactly "other"
            (Get-RulesLogEntry $result.Id)."request_X-Other-Request" | Should -BeExactly "other,rule"
        }

        It "sees the request headers of earlier middlewares, but not their response headers" {
            $result = Send-RulesRequest "outer"
            $result.Client["X-Seen-Request"] | Should -BeExactly "other"
            $result.Client["X-Seen-Original"] | Should -BeExactly "other"
            $result.Client["X-Seen-Response"] | Should -BeNullOrEmpty
            $result.Client["X-Other-Response"] | Should -BeExactly "other"
        }

        It "can be used twice in a chain" {
            $result = Send-RulesRequest "twice"
            $result.Backend["x-chain"] | Should -BeExactly "first,second"
            $result.Client["X-Chain"] | Should -BeExactly "second,first"
        }

        It "works <Route>" -ForEach @{ Route = "compress" }, @{ Route = "inner-compress" } {
            $result = Send-RulesRequest $Route -Headers "X-Id: 1", "Accept-Encoding: gzip" -ResponseHeaders "X-App-Id: 2" -CurlArguments "--compressed"
            $result.Client["Content-Encoding"] | Should -BeExactly "gzip"
            $result.Backend["x-backend-id"] | Should -BeExactly "1"
            $result.Client["X-Id"] | Should -BeExactly "1"
            $result.Client["X-App-Id"] | Should -BeNullOrEmpty
            (Get-RulesLogEntry $result.Id)."request_X-App-Id" | Should -BeExactly "2"
        }

        It "sends the changed request to mirrors, without what is only logged" {
            $result = Send-RulesRequest "mirror" -Headers "X-Id: mirrored" -ResponseHeaders "X-App-Id: 2"
            $result.Status | Should -BeExactly 200
            (Get-RulesLogEntry $result.Id)."request_X-App-Id" | Should -BeExactly "2"

            foreach ($attempt in 1..30) {
                $mirrored = & curl -s "$script:BaseUrl/mirror-last" | ConvertFrom-Json -AsHashtable
                if ($mirrored["X-Backend-Id"] -eq "mirrored") { break }
                Start-Sleep -Milliseconds 100
            }
            $mirrored["X-Backend-Id"] | Should -BeExactly "mirrored"
            $mirrored.Keys | Should -Not -Contain "X-Id"
            $mirrored.Keys | Should -Not -Contain "X-App-Id"
        }
    }

    Context "Configuration" {
        It "accepts rules from Docker labels" {
            $result = Send-RulesRequest "labels" -Headers "X-One: 12-test", "X-Aa: 1-a", "X-Aaa: 1-a", "X-Other: 34-prod" -ResponseHeaders "X-App-User: 42"
            $result.Status | Should -BeExactly 200
            $result.Backend["x-one"] | Should -BeExactly "test-12, added"
            $result.Backend["x-aa"] | Should -BeExactly "a-1"
            $result.Backend["x-aaa"] | Should -BeExactly "1-a"
            $result.Backend["x-other"] | Should -BeExactly "34-prod"
            $result.Client["X-App-User"] | Should -BeNullOrEmpty
            (Get-RulesLogEntry $result.Id)."request_X-App-User" | Should -BeExactly "42"
        }

        It "rejects <Name>" -ForEach $script:InvalidRules {
            & curl -s -o ([IO.Path]::GetTempFileName()) -w "%{http_code}" "$script:BaseUrl/invalid/$Name" | Should -BeExactly "404"
            $router = & curl -s "$script:TraefikApiUrl/api/http/routers/invalid-$Name@file" | ConvertFrom-Json
            $router.status | Should -BeExactly "disabled"
            $router.error -join " " | Should -Match $Message
        }
    }

    Context "Concurrency" {
        It "never mixes the headers of simultaneous requests" -ForEach @{ Route = "id" }, @{ Route = "mirror" } {
            $url = "$script:BaseUrl/rules/$Route"
            $run = [guid]::NewGuid().ToString()
            $mixed = 1..300 | ForEach-Object -ThrottleLimit 30 -Parallel {
                $response = Invoke-WebRequest "$($using:url)?run=$($using:run)&n=$_&h=X-App-Id:app-$_" -Headers @{ "X-Id" = "id-$_" } -TimeoutSec 20
                $backendId = ($response.Content | ConvertFrom-Json).headers."x-backend-id"
                if ("$($response.Headers["X-Id"])" -ne "id-$_" -or "$backendId" -ne "id-$_") { $_ }
            }
            $mixed | Should -BeNullOrEmpty

            foreach ($attempt in 1..50) {
                $lines = @(docker exec traefik grep -F $run /var/log/traefik/access.log)
                if ($lines.Count -ge 300) { break }
                Start-Sleep -Milliseconds 100
            }
            $lines.Count | Should -BeExactly 300
            $lines | ConvertFrom-Json | Where-Object {
                $_."request_X-App-Id" -ne "app-" + ($_.RequestPath -replace ".*&n=(\d+)&.*", '$1')
            } | Should -BeNullOrEmpty
        }

        It "does not crash Traefik" {
            docker inspect traefik --format "{{.RestartCount}}" | Should -BeExactly "0"
            docker logs traefik 2>&1 | Select-String "fatal error|panic" | Should -BeNullOrEmpty
        }
    }
}
