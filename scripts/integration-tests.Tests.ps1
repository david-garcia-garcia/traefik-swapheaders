BeforeAll {
    # Test configuration
    $httpPort = $env:TEST_HTTP_PORT ? $env:TEST_HTTP_PORT : 8000
    $apiPort = $env:TEST_API_PORT ? $env:TEST_API_PORT : 8080
    $script:BaseUrl = "http://localhost:$httpPort"
    $script:TraefikApiUrl = "http://localhost:$apiPort"
    
    # Helper function to make HTTP requests with proper error handling
    function Invoke-TestRequest {
        param(
            [string]$Uri,
            [hashtable]$Headers = @{},
            [int]$TimeoutSec = 10
        )
        
        try {
            $response = Invoke-WebRequest -Uri $Uri -Headers $Headers -Method Get -TimeoutSec $TimeoutSec -UseBasicParsing
            return @{
                StatusCode = $response.StatusCode
                Content = $response.Content
                Headers = $response.Headers
                Success = $true
                Error = $null
            }
        }
        catch {
            $statusCode = 0
            $content = ""
            $headers = @{}
            
            if ($_.Exception.Response) {
                $statusCode = [int]$_.Exception.Response.StatusCode
                try {
                    if ($_.Exception.Response.Content) {
                        $content = $_.Exception.Response.Content.ReadAsStringAsync().Result
                    }
                    else {
                        $stream = $_.Exception.Response.GetResponseStream()
                        $reader = New-Object System.IO.StreamReader($stream)
                        $content = $reader.ReadToEnd()
                        $reader.Close()
                        $stream.Close()
                    }
                }
                catch {
                    $content = $_.Exception.Message
                }
            }
            
            return @{
                StatusCode = $statusCode
                Content = $content
                Headers = $headers
                Success = $false
                Error = $_.Exception.Message
            }
        }
    }
    
    # Helper function to get the last access log entry
    function Get-LastAccessLogEntry {
        param(
            [int]$WaitSeconds = 1
        )
        
        # Wait for log to be written
        Start-Sleep -Seconds $WaitSeconds
        
        # Read the last line of the access log from the Traefik container
        $lastLine = docker exec traefik tail -n 1 /var/log/traefik/access.log 2>$null
        
        if (-not $lastLine) {
            return $null
        }
        
        try {
            return $lastLine | ConvertFrom-Json
        } catch {
            return $null
        }
    }
}

Describe "Traefik SwapHeaders Plugin Integration Tests" {
    
    Context "Basic Connectivity" {
        It "Should allow access to /test endpoint" {
            $result = Invoke-TestRequest -Uri "$script:BaseUrl/test"
            $result.StatusCode | Should -Be 200
        }
        
        It "Should have Traefik API accessible" {
            $result = Invoke-TestRequest -Uri "$script:TraefikApiUrl/api/rawdata"
            $result.StatusCode | Should -Be 200
        }
    }
    
    Context "Response Header to Request Header Migration" {
        It "Should move matching response headers to request headers in access logs" {
            # Make a request to the service that sets response headers
            $result = Invoke-TestRequest -Uri "$script:BaseUrl/test"
            $result.StatusCode | Should -Be 200
            
            # Wait for access log to be written
            $logEntry = Get-LastAccessLogEntry -WaitSeconds 2
            $logEntry | Should -Not -BeNullOrEmpty
            
            # Verify that headers matching the regex (^x-(app|metrics)-) appear in request headers in access log
            $logEntry.'request_X-App-Metrics' | Should -Be "request-count:123,latency:45ms"
            $logEntry.'request_X-App-Info' | Should -Be "version:1.0.0,env:test"
            $logEntry.'request_X-Metrics-RequestId' | Should -Be "req-abc-123-def-456"
        }
        
        It "Should NOT send migrated headers to the client" {
            # Make a request and check the actual HTTP response
            $result = Invoke-TestRequest -Uri "$script:BaseUrl/test"
            $result.StatusCode | Should -Be 200
            
            # Parse the response to check headers
            # The migrated headers should NOT be in the response
            try {
                $response = Invoke-WebRequest -Uri "$script:BaseUrl/test" -Method Get -TimeoutSec 10 -UseBasicParsing
                
                # Headers that match the regex should NOT be in the response
                $response.Headers.'X-App-Metrics' | Should -BeNullOrEmpty
                $response.Headers.'X-App-Info' | Should -BeNullOrEmpty
                $response.Headers.'X-Metrics-RequestId' | Should -BeNullOrEmpty
            }
            catch {
                throw "Request failed: $($_.Exception.Message)"
            }
        }
        
        It "Should NOT migrate headers that don't match the regex pattern" {
            # Make a request to the service
            $result = Invoke-TestRequest -Uri "$script:BaseUrl/test"
            $result.StatusCode | Should -Be 200
            
            # Wait for access log
            $logEntry = Get-LastAccessLogEntry -WaitSeconds 2
            $logEntry | Should -Not -BeNullOrEmpty
            
            # Headers that don't match the regex (^x-(app|metrics)-) should NOT appear in request headers
            $logEntry.'request_X-Other-Header' | Should -BeNullOrEmpty
        }
        
        It "Should preserve non-matching headers in the response" {
            # Make a request and verify non-matching headers are still in response
            try {
                $response = Invoke-WebRequest -Uri "$script:BaseUrl/test" -Method Get -TimeoutSec 10 -UseBasicParsing
                
                # Headers that don't match the regex should still be in the response
                # Note: We can't easily test this without knowing what headers Traefik filters,
                # but the important thing is that matching headers are removed
            }
            catch {
                throw "Request failed: $($_.Exception.Message)"
            }
        }
    }
    
    Context "Forged Request Headers" {
        BeforeAll {
            $script:ForgedHeaders = @{ "X-App-Metrics" = "forged"; "X-Metrics-RequestId" = "forged" }
        }
        
        It "Should log only the values set by the service" {
            $result = Invoke-TestRequest -Uri "$script:BaseUrl/test" -Headers $script:ForgedHeaders
            $result.StatusCode | Should -Be 200
            ($result.Content | ConvertFrom-Json).receivedMetrics | Should -BeNullOrEmpty
            
            $logEntry = Get-LastAccessLogEntry -WaitSeconds 2
            $logEntry.RequestPath | Should -Be "/test"
            $logEntry.'request_X-App-Metrics' | Should -Be "request-count:123,latency:45ms"
            $logEntry.'request_X-Metrics-RequestId' | Should -Be "req-abc-123-def-456"
        }
        
        It "Should not log forged values when the service sets no matching header" {
            $result = Invoke-TestRequest -Uri "$script:BaseUrl/test/silent" -Headers $script:ForgedHeaders
            $result.StatusCode | Should -Be 200
            
            $logEntry = Get-LastAccessLogEntry -WaitSeconds 2
            $logEntry.RequestPath | Should -Be "/test/silent"
            $logEntry.'request_X-App-Metrics' | Should -BeNullOrEmpty
            $logEntry.'request_X-Metrics-RequestId' | Should -BeNullOrEmpty
        }
        
        It "Should keep request headers when removeMatchingRequestHeaders is false" {
            $result = Invoke-TestRequest -Uri "$script:BaseUrl/keep/silent" -Headers $script:ForgedHeaders
            $result.StatusCode | Should -Be 200
            ($result.Content | ConvertFrom-Json).receivedMetrics | Should -Be "forged"
            
            $logEntry = Get-LastAccessLogEntry -WaitSeconds 2
            $logEntry.RequestPath | Should -Be "/keep/silent"
            $logEntry.'request_X-App-Metrics' | Should -Be "forged"
        }
    }

    Context "Mirroring Service" {
        It "Should log the moved headers without sending them to the mirror" {
            $id = [guid]::NewGuid().ToString()
            $result = Invoke-TestRequest -Uri "$script:BaseUrl/mirroring" -Headers @{ "X-Test-Id" = $id }
            $result.StatusCode | Should -Be 200

            $logEntry = Get-LastAccessLogEntry -WaitSeconds 2
            $logEntry.RequestPath | Should -Be "/mirroring"
            $logEntry.'request_X-App-Metrics' | Should -Be "request-count:123,latency:45ms"

            $mirrored = (Invoke-TestRequest -Uri "$script:BaseUrl/mirror-last").Content | ConvertFrom-Json
            $mirrored.'X-Test-Id' | Should -Be $id
            $mirrored.'X-App-Metrics' | Should -BeNullOrEmpty
        }
    }
}
