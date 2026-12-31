<#
.SYNOPSIS
    Get uncovered lines per file from SonarCloud with exact line numbers.
.DESCRIPTION
    Queries SonarCloud API for files with uncovered lines, then
    reads local coverage files (bin/coverage.out for Go, bin/lcov.info for JS)
    to extract exact uncovered line numbers.
.NOTES
    Run: .\scripts\get-uncovered-lines.ps1 -ProjectKey fitness-platform
    Or:  .\scripts\get-uncovered-lines.ps1 -ProjectKey fitness-platform -ExportJson

    Prerequisites for exact line numbers:
      - Go:    go test -short -covermode=atomic -coverprofile=bin/coverage.out ./...
      - JS:    npm --prefix web run test -- --coverage (generates bin/lcov.info)
    Token:     -Token <SONAR_TOKEN> or $env:SONAR_TOKEN
#>

param(
    [Parameter(Mandatory = $false)]
    [string]$ProjectKey = "fitness-platform",

    [Parameter(Mandatory = $false)]
    [string]$BaseUrl = "https://sonarcloud.io",

    [Parameter(Mandatory = $false)]
    [string]$Token = "",

    [Parameter(Mandatory = $false)]
    [switch]$ExportJson
)

if ([string]::IsNullOrWhiteSpace($Token)) {
    $Token = $env:SONAR_TOKEN
}

$headers = @{}
if (-not [string]::IsNullOrWhiteSpace($Token)) {
    $headers["Authorization"] = "Bearer $Token"
}

function Get-SonarResource {
    param([string]$Uri)
    $splat = @{ Uri = $Uri; Method = 'Get'; ErrorAction = 'Stop' }
    if ($headers.Count -gt 0) {
        $splat['Headers'] = $headers
    }
    Invoke-RestMethod @splat
}

# Parse Go coverage.out (format: github.com/MAMUER/project/file.go:line.col,line.col count 0)
function Get-GoUncoveredLines {
    param([string]$CoverageFile, [string]$FilePath)
    $lines = @()
    if (-not (Test-Path $CoverageFile)) { return $lines }
    $content = Get-Content $CoverageFile
    $targetNorm = $FilePath.Replace("\", "/")
    foreach ($line in $content) {
        # Match: github.com/MAMUER/project/file.go:10.1,20.1 4 0  (last field 0 = uncovered)
        if ($line -match "^([^:]+):(\d+)\.\d+,\d+\.\d+\s+\d+\s+0$") {
            $covFile = $Matches[1].Replace("\", "/")
            $covLine = [int]$Matches[2]
            if ($covFile -eq $targetNorm -or $covFile.EndsWith("/$targetNorm")) {
                $lines += $covLine
            }
        }
    }
    return ($lines | Sort-Object -Unique)
}

# Parse LCOV coverage (format: DA:line,count)
function Get-JsUncoveredLines {
    param([string]$CoverageFile, [string]$FilePath)
    $lines = @()
    if (-not (Test-Path $CoverageFile)) { return $lines }
    $content = Get-Content $CoverageFile
    $currentFile = ""
    # Normalize target path: web/src/components/Captcha.jsx -> src/components/Captcha.jsx
    $targetNorm = $FilePath.Replace("\", "/")
    if ($targetNorm.StartsWith("web/")) {
        $targetNorm = $targetNorm.Substring(4)  # remove "web/" prefix
    }
    foreach ($line in $content) {
        if ($line -match "^SF:(.+)$") {
            $currentFile = $Matches[1].Replace("\", "/")
        }
        elseif ($line -match "^DA:(\d+),(\d+)$") {
            $covLine = [int]$Matches[1]
            $covCount = [int]$Matches[2]
            if ($covCount -eq 0 -and $currentFile -ne "") {
                if ($currentFile -eq $targetNorm -or $currentFile.EndsWith("/$targetNorm")) {
                    $lines += $covLine
                }
            }
        }
    }
    return ($lines | Sort-Object -Unique)
}

# Parse Python coverage.xml
function Get-PyUncoveredLines {
    param([string]$CoverageFile, [string]$FilePath)
    $lines = @()
    if (-not (Test-Path $CoverageFile)) { return $lines }
    try {
        $xml = [xml](Get-Content $CoverageFile)
        $targetNorm = $FilePath.Replace("\", "/")
        foreach ($class in $xml.coverage.classes.class) {
            $fileName = $class.filename.Replace("\", "/")
            if ($fileName -eq $targetNorm -or $fileName.EndsWith($targetNorm)) {
                foreach ($line in $class.lines.line) {
                    if ([int]$line.hits -eq 0) {
                        $lines += [int]$line.number
                    }
                }
            }
        }
    } catch {}
    return ($lines | Sort-Object -Unique)
}

# 1. Overall project metrics
$apiUrl = "$BaseUrl/api/measures/component?component=$ProjectKey&metricKeys=coverage,uncovered_lines,new_coverage,new_uncovered_lines"

try {
    $response = Get-SonarResource -Uri $apiUrl
    $component = $response.component

    if (-not $component) {
        Write-Error "Component not found: $ProjectKey"
        exit 1
    }

    $measures = @{}
    foreach ($m in $component.measures) {
        $measures[$m.metric] = $m.value
    }

    $totalLines   = [int]($measures['lines'])
    $coveredLines = [int]($measures['covered_lines'])
    $uncoveredLines = [int]($measures['uncovered_lines'])
    $coveragePct  = [double]($measures['coverage'])

    Write-Host "Project: $ProjectKey" -ForegroundColor Yellow
    Write-Host "Total lines: $totalLines" -ForegroundColor Gray
    Write-Host "Covered lines: $coveredLines" -ForegroundColor Gray
    Write-Host "Uncovered lines: $uncoveredLines" -ForegroundColor Yellow
    Write-Host "Coverage: $([math]::Round($coveragePct, 2))%" -ForegroundColor Gray
    Write-Host ""

    # 2. Get list of files with uncovered lines from SonarCloud
    $treeUrl = "$BaseUrl/api/components/tree?component=$ProjectKey&qualifiers=FIL&ps=500"
    $treeResponse = Get-SonarResource -Uri $treeUrl

    $uncoveredFiles = @{}
    $fileCount = 0

    foreach ($c in $treeResponse.components) {
        $fileCount++
        $fileKey = $c.key
        $filePath = $c.path

        $fileMetricUrl = "$BaseUrl/api/measures/component?component=$fileKey&metricKeys=uncovered_lines"
        $fileMetricResponse = Get-SonarResource -Uri $fileMetricUrl

        if ($fileMetricResponse.component.measures) {
            $m2 = $fileMetricResponse.component.measures | Where-Object { $_.metric -eq 'uncovered_lines' }
            if ($null -ne $m2) {
                $uncoveredCount = [int]$m2.value
                if ($uncoveredCount -gt 0) {
                    $uncoveredFiles[$fileKey] = $uncoveredCount
                }
            }
        }
    }

    Write-Host "Scanned $fileCount files." -ForegroundColor Gray
    Write-Host ""

    if ($uncoveredFiles.Count -eq 0) {
        Write-Host "No uncovered lines found." -ForegroundColor Green
        exit 0
    }

    # 3. Auto-generate coverage files if missing
    $goCoverage = "bin/coverage.out"
    $jsCoverage = "web/coverage/lcov.info"
    $pyCoverage = "coverage.xml"
    if (-not (Test-Path $pyCoverage)) { $pyCoverage = "bin/coverage.xml" }

    $hasGoCov = Test-Path $goCoverage
    $hasJsCov = Test-Path $jsCoverage
    $hasPyCov = Test-Path $pyCoverage

    if (-not $hasGoCov) {
        Write-Host "Generating Go coverage..." -ForegroundColor Cyan
        go test -short -covermode=atomic -coverprofile="$goCoverage" ./... | Out-Null
        $hasGoCov = Test-Path $goCoverage
        Write-Host "Go coverage generated: $hasGoCov" -ForegroundColor Gray
    }

    if (-not $hasJsCov) {
        Write-Host "Generating JS coverage..." -ForegroundColor Cyan
        npm --prefix web run test -- --coverage | Out-Null
        $hasJsCov = Test-Path $jsCoverage
        Write-Host "JS coverage generated: $hasJsCov" -ForegroundColor Gray
    }

    if (-not $hasPyCov) {
        Write-Host "Generating Python coverage..." -ForegroundColor Cyan
        $pyTestFiles = Get-ChildItem -Recurse -Filter "*test*.py" | Where-Object { $_.FullName -notlike "*scripts*" -and $_.FullName -notlike "*web*" } | Select-Object -ExpandProperty FullName
        if ($pyTestFiles.Count -gt 0) {
            coverage run -m pytest $pyTestFiles | Out-Null
            coverage xml | Out-Null
        } else {
            coverage run -m pytest | Out-Null
            coverage xml | Out-Null
        }
        $hasPyCov = Test-Path $pyCoverage
        Write-Host "Python coverage generated: $hasPyCov" -ForegroundColor Gray
    }

    if (-not $hasGoCov -and -not $hasJsCov -and -not $hasPyCov) {
        Write-Host "WARNING: No local coverage files. Exact line numbers unavailable." -ForegroundColor Red
        Write-Host ""
    }

    # 4. Output exact uncovered lines per file
    Write-Host "=== Uncovered lines (exact line numbers) ===" -ForegroundColor Yellow
    Write-Host ("=" * 70) -ForegroundColor Cyan

    $allUncovered = @{}

    foreach ($fileKey in $uncoveredFiles.Keys | Sort-Object) {
        $count = $uncoveredFiles[$fileKey]
        $filePath = ($treeResponse.components | Where-Object { $_.key -eq $fileKey }).path

        $exactLines = @()

        $ext = [System.IO.Path]::GetExtension($filePath)
        switch ($ext) {
            ".go"  { if ($hasGoCov) { $exactLines = Get-GoUncoveredLines -CoverageFile $goCoverage -FilePath $filePath } }
            ".js"  { if ($hasJsCov) { $exactLines = Get-JsUncoveredLines -CoverageFile $jsCoverage -FilePath $filePath } }
            ".jsx" { if ($hasJsCov) { $exactLines = Get-JsUncoveredLines -CoverageFile $jsCoverage -FilePath $filePath } }
            ".py"  { if ($hasPyCov) { $exactLines = Get-PyUncoveredLines -CoverageFile $pyCoverage -FilePath $filePath } }
        }

        if ($exactLines.Count -gt 0) {
            $lineStr = ($exactLines -join ", ")
            Write-Host "$filePath : $lineStr" -ForegroundColor Gray
            $allUncovered[$filePath] = $lineStr
        } else {
            if ($ext -eq ".py" -and $hasPyCov) {
                # Locally fully covered - skip from output
            } elseif ($ext -eq ".py") {
                Write-Host "$filePath : $count uncovered lines (no Python coverage data - run: coverage run -m pytest && coverage xml)" -ForegroundColor Gray
                $allUncovered[$filePath] = "$count lines (no coverage data)"
            } else {
                Write-Host "$filePath : $count uncovered lines (coverage file not available for exact lines)" -ForegroundColor Gray
                $allUncovered[$filePath] = "$count lines (no coverage data)"
            }
        }
    }

    Write-Host ""

    if ($ExportJson) {
        $jsonFile = "uncovered-lines.json"
        $result = @{}
        foreach ($file in $allUncovered.Keys) {
            $result[$file] = $allUncovered[$file]
        }
        $result | ConvertTo-Json -Depth 3 | Out-File -FilePath $jsonFile -Encoding utf8
        Write-Host "Result saved to: $jsonFile" -ForegroundColor Green
    }
}
catch {
    Write-Error "SonarCloud API error: $_"
    exit 1
}
