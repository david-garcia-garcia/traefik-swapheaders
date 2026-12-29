# Bugs that https://github.com/tomMoulard/htransformation had, tested through Traefik.
# Each test names the issue or pull request of that repository.

BeforeAll {
    . (Join-Path $PSScriptRoot "RulesRequest.ps1")
}

Describe "Bugs of htransformation" {

    It "replace keeps a value that does not match (#33)" {
        $result = Send-OnBothSides "/past/no-match" @("X-A: other")
        Assert-OnBothSides $result "X-A" @("other")
    }

    It "every action accepts a missing header (#33)" {
        $result = Send-OnBothSides "/past/missing" @("X-A: kept")
        Assert-OnBothSides $result "X-A" @("kept")
        Assert-OnBothSides $result "X-Missing" $null
        Assert-OnBothSides $result "X-Copied" $null
    }

    It "replace changes every match and keeps repeated headers (#48, #72, #94)" {
        $result = Send-OnBothSides "/past/replace-all" @("X-A: input,input;input", "X-A: other", "X-A: input")
        Assert-OnBothSides $result "X-A" @("output,output;output", "other", "output")
    }

    It "replace keeps the spaces of the value and of the rule (#97)" {
        $result = Send-OnBothSides "/past/spaces" @("X-A: 1; a;2 ;  a3")
        Assert-OnBothSides $result "X-A" @("1;  b ;2 ;   b 3")
    }

    It "Docker labels keep the spaces of the rule (#97)" {
        $result = Send-RulesRequest -Path "/past/labels" -Headers "X-A: 1a2", "X-B: start"
        $result.Backend["x-a"] | Should -BeExactly "1 b 2"
        $result.Backend["x-b"] | Should -BeExactly "start end"
    }

    It "replace changes the cookies of the backend, also with nothing (#50, #113, #118)" {
        $result = Send-RulesRequest -Path "/past/cookies" -ResponseHeaders @(
            "Set-Cookie: a=1; Domain=abc.example; Secure; Path=/", "Set-Cookie: b=2; Secure", "Set-Cookie: c=3")
        $result.Client["Set-Cookie"] | Should -BeExactly @("a=1; Domain=other.example; Path=/", "b=2", "c=3")
    }

    It "every action changes the headers that the backend sends (#42, #51, #58)" {
        $result = Send-RulesRequest -Path "/past/response" -Status 302 -ResponseHeaders @(
            "X-Set: sent", "X-Deleted: sent", "X-Joined: sent", "X-Old-A: 1", "X-Old-A: 2", "X-Old-B: 3", "X-Case: SENT", "Location: http://app.example/login")
        $result.Status | Should -BeExactly 302
        $result.Client["X-Set"] | Should -BeExactly "rule"
        $result.Client["X-Deleted"] | Should -BeNullOrEmpty
        $result.Client["X-Joined"] | Should -BeExactly "sent, rule"
        $result.Client["X-New"] | Should -BeExactly @("1", "2", "3")
        $result.Client["X-Old-A"] | Should -BeNullOrEmpty
        $result.Client["X-Old-B"] | Should -BeNullOrEmpty
        $result.Client["X-Case"] | Should -BeExactly "sent"
        $result.Client["Location"] | Should -BeExactly "https://app.example/login"
    }

    It "a value can go before the existing ones (#18, #46)" {
        $result = Send-OnBothSides "/past/prepend" @("X-List: a,b", "X-A: 1.1.1.1", "X-B: 2.2.2.2")
        Assert-OnBothSides $result "X-List" @("first,a,b")
        Assert-OnBothSides $result "X-A" @("2.2.2.2,1.1.1.1")
        Assert-OnBothSides $result "X-B" @("2.2.2.2")
        Assert-OnBothSides $result "X-Previous" $null
    }
}
