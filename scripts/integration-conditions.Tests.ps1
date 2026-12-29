# Conditions of the rules, onlyIfMissing and literal values, tested through Traefik.
# The rules are in dynamic/conditions.yml, and the ones of the labels in docker-compose.yml.

BeforeAll {
    . (Join-Path $PSScriptRoot "RulesRequest.ps1")
}

Describe "Conditions" {

    It "status <Status> gives <Expected>" -ForEach @(
        @{ Status = 200; Expected = @("X-Ok") }
        @{ Status = 204; Expected = @("X-Ok") }
        @{ Status = 302; Expected = @() }
        @{ Status = 403; Expected = @("X-Client-Error") }
        @{ Status = 404; Expected = @("X-Client-Error", "X-Not-Found") }
        @{ Status = 503; Expected = @("X-Server-Error") }
    ) {
        $result = Send-RulesRequest -Path "/when/status" -Status $Status
        $result.Status | Should -BeExactly $Status
        foreach ($name in "X-Ok", "X-Client-Error", "X-Not-Found", "X-Server-Error") {
            $result.Client[$name] | Should -BeExactly ($name -in $Expected ? "1" : $null) -Because $name
        }
    }

    It "sees the status that Traefik and later middlewares give" {
        (Send-RulesRequest -Path "/when/down").Client["X-Server-Error"] | Should -BeExactly "1"
        (Send-RulesRequest -Path "/when/denied").Client["X-Client-Error"] | Should -BeExactly "1"
    }

    It "not is the opposite" {
        (Send-RulesRequest -Path "/when/status-not" -Status 200).Client["X-Not-Ok"] | Should -BeNullOrEmpty
        (Send-RulesRequest -Path "/when/status-not" -Status 404).Client["X-Not-Ok"] | Should -BeExactly "1"
    }

    It "reads headers: <Sent>" -ForEach @(
        @{ Sent = @("Content-Type: text/html; charset=utf-8"); Expected = @("X-Html", "X-No-Cookies") }
        @{ Sent = @("Content-Type: image/png", "Set-Cookie: a=1"); Expected = @("X-Not-Html", "X-Has-Cookies") }
        @{ Sent = @("Content-Type: image/png", "Set-Cookie: a=1", "Set-Cookie: b=2"); Expected = @("X-Not-Html", "X-Has-Cookies", "X-Has-B") }
    ) {
        $result = Send-RulesRequest -Path "/when/header" -ResponseHeaders $Sent
        foreach ($name in "X-Html", "X-Not-Html", "X-Has-Cookies", "X-No-Cookies", "X-Has-B") {
            $result.Client[$name] | Should -BeExactly ($name -in $Expected ? "1" : $null) -Because $name
        }
    }

    It "needs every condition" {
        $html = "Content-Type: text/html"
        (Send-RulesRequest -Path "/when/both" -Status 500 -ResponseHeaders $html).Client["X-Both"] | Should -BeExactly "1"
        (Send-RulesRequest -Path "/when/both" -Status 200 -ResponseHeaders $html).Client["X-Both"] | Should -BeNullOrEmpty
        (Send-RulesRequest -Path "/when/both" -Status 500).Client["X-Both"] | Should -BeNullOrEmpty
    }

    It "sees what the earlier rules did" {
        $result = Send-RulesRequest -Path "/when/order"
        $result.Client["X-Second"] | Should -BeExactly "1"
        $result.Client["X-Third"] | Should -BeNullOrEmpty
    }

    It "reads the request, the original request and the host" {
        $result = Send-RulesRequest -Path "/when/sources" -Headers "Host: client.example", "X-Mode: sent"
        $result.Backend["x-mode"] | Should -BeExactly "rule"
        $result.Backend["x-seen"] | Should -BeExactly "1"
        $result.Client["X-From-Request"] | Should -BeExactly "1"
        $result.Client["X-From-Original"] | Should -BeExactly "1"

        $result = Send-RulesRequest -Path "/when/sources" -Headers "Host: other.example", "X-Mode: other"
        $result.Backend["x-mode"] | Should -BeExactly "other"
        $result.Backend["x-seen"] | Should -BeNullOrEmpty
        $result.Client["X-From-Request"] | Should -BeNullOrEmpty
        $result.Client["X-From-Original"] | Should -BeNullOrEmpty
    }

    It "103 Early Hints have their own status" {
        $result = Send-RulesRequest -Path "/when/hints" -HintHeaders "Link: a", "X-Final: 1" -ResponseHeaders "Link: a", "X-Final: 1"
        $result.Hints["Link"] | Should -BeNullOrEmpty
        $result.Hints["X-Final"] | Should -BeExactly "1"
        $result.Client["Link"] | Should -BeExactly "a"
        $result.Client["X-Final"] | Should -BeNullOrEmpty
    }

    It "works in Docker labels" {
        (Send-RulesRequest -Path "/past/labels" -Status 500).Client["X-Error"] | Should -BeExactly "true"
        (Send-RulesRequest -Path "/past/labels" -Status 200).Client["X-Error"] | Should -BeNullOrEmpty
        (Send-RulesRequest -Path "/past/labels" -Status 500 -Headers "X-Quiet: 1").Client["X-Error"] | Should -BeNullOrEmpty
        (Send-RulesRequest -Path "/past/labels" -Status 500 -ResponseHeaders "X-Error: backend").Client["X-Error"] | Should -BeExactly "backend"
    }
}

Describe "onlyIfMissing" {
    It "writes the headers that do not exist" {
        $result = Send-OnBothSides "/when/missing" @("X-Source: source", "X-Old: old")
        Assert-OnBothSides $result "X-Set" @("rule")
        Assert-OnBothSides $result "X-Copied" @("source")
        Assert-OnBothSides $result "X-Source" @("source")
        Assert-OnBothSides $result "X-New" @("old")
        Assert-OnBothSides $result "X-Old" $null
    }

    It "changes nothing when the header exists" {
        $result = Send-OnBothSides "/when/missing" @("X-Source: source", "X-Old: old", "X-Set: 1", "X-Set: 2", "X-Copied: sent", "X-New: sent")
        Assert-OnBothSides $result "X-Set" @("1", "2")
        Assert-OnBothSides $result "X-Copied" @("sent")
        Assert-OnBothSides $result "X-New" @("sent")
        Assert-OnBothSides $result "X-Old" @("old")
    }

    It "decides for each header that a regex selects" {
        $result = Send-RulesRequest -Path "/when/missing-regex" -Headers "X-App-A: request", "X-App-B: request" -ResponseHeaders "X-App-A: backend"
        $result.Client["X-App-A"] | Should -BeExactly "backend"
        $result.Client["X-App-B"] | Should -BeExactly "request"
    }
}

Describe "Values" {
    # Generated values are planned as another field, so nothing inside value can have a meaning
    It "are written as they are" {
        (Send-RulesRequest -Path "/when/literal").Backend["x-literal"] | Should -BeExactly '${path} {uuid} $1 %REQ(:PATH)%'
    }
}
