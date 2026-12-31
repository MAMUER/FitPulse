<#
.SYNOPSIS
    Get uncovered lines per file from SonarCloud.
.DESCRIPTION
    Queries SonarCloud API for files with uncovered lines, then
    fetches each file's coverage page and extracts exact uncovered
    line numbers from HTML.
.NOTES
    Run: .\scripts\get-uncovered-lines.ps1 -ProjectKey MAMUER_fitness-platform
    Or:  .\scripts\get-uncovered-lines.ps1 -ProjectKey fitness-platform -ExportJson
#>

param(
    [Parameter(Mandatory = $false)]
    [string]$ProjectKey = "fitness-platform",

    [Parameter(Mandatory = $false)]
    [string]$BaseUrl = "https://sonarcloud.io",

    [Parameter(Mandatory = $false)]
    [switch]$ExportJson
)

# 1. Overall project metrics
$apiUrl = "$BaseUrl/api/measures/component?component=$ProjectKey&metricKeys=coverage,uncovered_lines,new_coverage,new_uncovered_lines&additionalFields=.none"

try {
    $response = Invoke-RestMethod -Uri $apiUrl -Method Get -ErrorAction Stop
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

    # 2. Get per-file uncovered lines count
    $fileMetricUrl = "$BaseUrl/api/measures/search?component=$ProjectKey&metricKeys=uncovered_lines&ps=500"
    $fileResponse = Invoke-RestMethod -Uri $fileMetricUrl -Method Get -ErrorAction Stop

    $uncoveredFiles = @{}
    foreach ($m in $fileResponse.components) {
        $filePath = $m.component
        $m2 = $m.measures | Where-Object { $_.metric -eq 'uncovered_lines' }
        if ($null -ne $m2) {
            $uncoveredCount = [int]$m2.value
            if ($uncoveredCount -gt 0) {
                $uncoveredFiles[$filePath] = $uncoveredCount
            }
        }
    }

    if ($uncoveredFiles.Count -eq 0) {
        Write-Host "No uncovered lines found." -ForegroundColor Green
        exit 0
    }

    Write-Host "Files with uncovered lines:" -ForegroundColor Yellow
    Write-Host ("=" * 70) -ForegroundColor Cyan

    $allUncovered = @{}

    foreach ($file in $uncoveredFiles.Keys | Sort-Object) {
        $count = $uncoveredFiles[$file]
        Write-Host "$file : $count uncovered lines" -ForegroundColor Gray

        # 3. Fetch file page to extract exact uncovered line numbers
        $fileUrl = "$BaseUrl/project/file?component=$ProjectKey%3A$file&metricKeys=uncovered_lines"

        try {
            $filePage = Invoke-RestMethod -Uri $fileUrl -Method Get -ErrorAction Stop

            $uncoveredLinesInFile = @()

            # Pattern: data-line="N" inside uncovered td
            $allMatches = $filePage | Select-String -Pattern 'data-line=(?<line>\d+)' -AllMatches
            foreach ($match in $allMatches) {
                foreach ($g in $match.Groups['line']) {
                    if ($g.Success -and $g.Value -ne '') {
                        $uncoveredLinesInFile += [int]$g.Value
                    }
                }
            }

            if ($uncoveredLinesInFile.Count -gt 0) {
                $sorted = ($uncoveredLinesInFile | Sort-Object -Unique)
                $allUncovered[$file] = ($sorted -join ", ")
            } else {
                $allUncovered[$file] = "$count lines (could not parse exact line numbers from HTML - open page in browser)"
            }
        }
        catch {
            $allUncovered[$file] = "$count lines (failed to fetch page: $_)"
        }
    }

    Write-Host ""
    Write-Host "=== Detailed uncovered lines ===" -ForegroundColor Yellow
    foreach ($file in $allUncovered.Keys | Sort-Object) {
        Write-Host "$file : $($allUncovered[$file])" -ForegroundColor Gray
    }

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