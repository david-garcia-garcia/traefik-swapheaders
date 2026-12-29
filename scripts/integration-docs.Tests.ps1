# Runs the examples of the documentation. The tables of docs/examples-*.md say what each party
# sees, and each one is a test here, so an example cannot be wrong or out of date.
# See test-service-response-headers/examples.py for how Traefik gets the examples.

BeforeDiscovery {
    $docs = Join-Path $PSScriptRoot ".." "docs"

    # Every "###" section is one example: its configuration, and one or more tables
    $script:Examples = @()
    $script:WithoutTable = @()
    foreach ($page in Get-ChildItem $docs -Filter "examples-*.md") {
        $text = (Get-Content $page -Raw) -replace "`r", ""
        foreach ($section in ($text -split "(?m)^### " | Select-Object -Skip 1)) {
            $title = ($section -split "\n", 2)[0]
            $code = [regex]::Match($section, '(?s)```(\w+)\n(.*?)\n```')
            $middleware = [regex]::Match($code.Value, '(?m)^    ([\w-]+):$|middlewares\.([\w-]+)\.')
            $name = $middleware.Groups[1].Value + $middleware.Groups[2].Value
            $tables = [regex]::Matches($section, '(?m)^\| Who \| Headers \|\n\| --- \| --- \|\n((?:\|.*\|\n?)+)')
            if (-not $name -or -not $tables.Count) { $script:WithoutTable += "$($page.Name): $title" }

            $number = 0
            foreach ($table in $tables) {
                $number++
                $rows = @{}
                foreach ($row in $table.Groups[1].Value.Trim() -split "\n") {
                    $who, $headers = ($row.Trim("|") -split "\|", 2).Trim()
                    $rows[$who] = @([regex]::Matches($headers, '`([^`]+)`') | ForEach-Object { $_.Groups[1].Value })
                }
                $script:Examples += @{
                    Page = $page.Name; Title = $title; Name = $name; Number = $number; Rows = $rows
                    Language = $code.Groups[1].Value; Code = $code.Groups[2].Value
                }
            }
        }
    }

    # The errors of the reference: the message is in the first column
    $errors = ((Get-Content (Join-Path $docs "configuration.md") -Raw) -split "(?m)^## Errors")[1]
    $script:Errors = [regex]::Matches($errors, '(?m)^\| (`.*?) \| ') | ForEach-Object {
        [regex]::Matches($_.Groups[1].Value, '`([^`]+)`') | ForEach-Object { $_.Groups[1].Value.TrimEnd(" ", "…") }
    }

    # Every combination of phase, action and headers that the plugin accepts
    $script:Combinations = @("set", "delete", "replace", "case") | ForEach-Object {
        "onRequest $_ request"; "onResponse $_ request"; "onResponse $_ response"
    }
    $script:Combinations += @(
        "onRequest copy request request", "onRequest copy originalRequest request", "onRequest move request request"
        "onResponse copy request request", "onResponse copy request response"
        "onResponse copy response request", "onResponse copy response response"
        "onResponse copy originalRequest request", "onResponse copy originalRequest response"
        "onResponse move request request", "onResponse move request response"
        "onResponse move response request", "onResponse move response response"
    )
    # Every option of each action
    $script:Options = @(
        "set append", "set separator", "delete header", "delete headerRegex", "replace header", "replace headerRegex"
        "replace replacement", "replace without replacement", "case header", "case headerRegex", "case lower", "case upper"
        "copy header", "copy headerRegex", "copy toHeader", "copy without toHeader"
        "move header", "move headerRegex", "move toHeader", "move without toHeader", "move append", "move separator"
        "set onlyIfMissing", "copy onlyIfMissing", "move onlyIfMissing"
        "when request", "when response", "when originalRequest", "when status", "when not", "when without pattern", "when several"
    )
}

BeforeAll {
    . (Join-Path $PSScriptRoot "RulesRequest.ps1")
    $script:apiPort = $env:TEST_API_PORT ? $env:TEST_API_PORT : 8080

    # Traefik asks for the examples every second, and may have started before the service that has them
    foreach ($attempt in 1..30) {
        $loaded = @(& curl -s "http://localhost:$apiPort/api/http/middlewares?per_page=1000" | ConvertFrom-Json -AsHashtable)
        if ($loaded | Where-Object { $_.provider -eq "http" }) { break }
        Start-Sleep 1
    }

    # The rules of the examples as Traefik has read them: "phase action headers" and "action option"
    $script:Combined = @()
    $script:Used = @()
    foreach ($middleware in $loaded | Where-Object { $_.provider -eq "http" -and $_.type -eq "swapheaders" }) {
        foreach ($phase in "onRequest", "onResponse") {
            foreach ($rule in $middleware.plugin.swapheaders[$phase]) {
                $script:Combined += (@($phase, $rule.action, $rule.target, $rule.from, $rule.to) | Where-Object { $_ }) -join " "
                $script:Used += $rule.Keys | ForEach-Object { "$($rule.action) $_" }
                $script:Used += "$($rule.action) $($rule.value)"
                foreach ($condition in $rule.when) {
                    $script:Used += "when $($condition.from)"
                    if ($condition.not) { $script:Used += "when not" }
                    if (-not $condition.pattern) { $script:Used += "when without pattern" }
                }
                if ($rule.when.Count -gt 1) { $script:Used += "when several" }
                foreach ($option in "replacement", "toHeader") {
                    if (-not $rule[$option]) { $script:Used += "$($rule.action) without $option" }
                }
            }
        }
    }

    function Assert-Headers([string[]]$Lines, [scriptblock]$Find, [string]$Who) {
        $expected = ConvertTo-HeaderTable $Lines
        foreach ($name in $expected.Keys) {
            $values = & $Find $name
            $values | Should -BeExactly $expected[$name] -Because "$Who $name"
        }
    }
}

Describe "Documentation examples" {
    It "<Page> › <Title> (<Number>)" -ForEach $script:Examples {
        $status = $Rows["Response status"] ? [int]$Rows["Response status"][0] : 200
        $result = Send-RulesRequest -Path "/examples/$Name" -Headers $Rows["Client sends"] -ResponseHeaders $Rows["Service responds with"] -Status $status
        $result.Status | Should -BeExactly $status
        $log = Get-RulesLogEntry $result.Id

        Assert-Headers $Rows["Service receives"] { param($name) $result.Backend[$name.ToLower()] } "the service receives"
        Assert-Headers $Rows["Client receives"] { param($name) $result.Client[$name] } "the client receives"
        Assert-Headers $Rows["Access log has"] { param($name) $log["request_$name"] } "the log has"
        foreach ($name in $Rows["Service does not receive"]) { $result.Backend.Keys | Should -Not -Contain $name.ToLower() }
        foreach ($name in $Rows["Client does not receive"]) { $result.Client.Keys | Should -Not -Contain $name }
        foreach ($name in $Rows["Access log does not have"]) { $log.Keys | Should -Not -Contain "request_$name" }

        $known = "Client sends", "Service receives", "Service does not receive", "Service responds with", "Response status", "Client receives", "Client does not receive", "Access log has", "Access log does not have"
        $Rows.Keys | Where-Object { $_ -notin $known } | Should -BeNullOrEmpty -Because "a row with another name would not be checked"
    }

    It "every example has a configuration and a table" -TestCases @{ Missing = $script:WithoutTable; Count = $script:Examples.Count } {
        $Missing | Should -BeNullOrEmpty
        $Count | Should -BeGreaterThan 50
    }

    It "the <Language> example is the one that runs" -ForEach ($script:Examples | Where-Object { $_.Name -in "format-labels", "format-toml" }) {
        $file = $Language -eq "toml" ? "scripts/dynamic/examples.toml" : "docker-compose.yml"
        $lines = Get-Content (Join-Path $PSScriptRoot ".." $file) | ForEach-Object Trim
        $Code -split "\n" | Where-Object { $_ -and $_ -ne "labels:" } | ForEach-Object { $lines | Should -Contain $_.Trim() }
    }

    It "the list of examples has: <Title>" -ForEach ($script:Examples | Where-Object { $_.Number -eq 1 }) {
        Get-Content (Join-Path $PSScriptRoot ".." "docs" "examples.md") -Raw | Should -Match ([regex]::Escape("[$Title]($Page#"))
    }

    It "Traefik reports the documented error: <_>" -ForEach $script:Errors {
        $reported = & curl -s "http://localhost:$apiPort/api/http/routers?per_page=1000" | ConvertFrom-Json | Where-Object name -Like "invalid-*" | ForEach-Object error
        $reported -join "`n" | Should -Match ([regex]::Escape($_))
    }

    It "there is an example of: <_>" -ForEach $script:Combinations {
        $script:Combined | Should -Contain $_
    }

    It "there is an example of the option: <_>" -ForEach $script:Options {
        $script:Used | Should -Contain $_
    }

    It "debug logs the applied rule and its headers, without values" {
        Send-RulesRequest -Path "/examples/debug-rules" -Headers "X-Tmp-Logged: s3cret-value" | Out-Null
        $lines = docker logs traefik 2>&1 | Select-String "X-Tmp-Logged" | Where-Object { $_ -match "applied rule" }
        $lines | Should -Not -BeNullOrEmpty
        $lines[0] | Should -Match ([regex]::Escape('"rule":"onRequest[0]"'))
        $lines[0] | Should -Match ([regex]::Escape('"headers":["X-Tmp-Logged"]'))
        docker logs traefik 2>&1 | Select-String "applied rule" | Where-Object { $_ -match "s3cret-value" -or $_ -match "onRequest\[1\].*debug-rules" } | Should -BeNullOrEmpty
    }
}
