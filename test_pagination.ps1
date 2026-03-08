$ErrorActionPreference = "Stop"

# Configuration
$baseUrl = "http://localhost:8080"
$loginUrl = "$baseUrl/auth/login"
$levelsUrl = "$baseUrl/crosswords/levels"
$questionsUrl = "$baseUrl/questions"
$leaderboardUrl = "$baseUrl/crosswords/leaderboard"

# Credentials
$username = "admin_pagination_test"
$password = "password123"

# Register Admin (Ensure user exists)
$registerBody = @{
    username = $username
    password = $password
    role = "admin"
    api_key = "pagination_key"
} | ConvertTo-Json

Write-Host "Registering admin..."
try {
    $null = Invoke-RestMethod -Uri "$baseUrl/auth/register" -Method Post -Body $registerBody -ContentType "application/json"
    Write-Host "Registered admin: $username"
} catch {
    Write-Host "Registration skipped (user might exist)."
}

# Login
Write-Host "Logging in..."
$loginBody = @{
    username = $username
    password = $password
} | ConvertTo-Json

try {
    $loginResponse = Invoke-RestMethod -Uri $loginUrl -Method Post -Body $loginBody -ContentType "application/json"
    $token = $loginResponse.data.token
    Write-Host "Login successful. Token: $token"
} catch {
    Write-Error "Login failed: $_"
}

$headers = @{
    Authorization = "Bearer $token"
}

function Test-Pagination {
    param (
        [string]$Url,
        [string]$Name
    )

    Write-Host "Testing pagination for ${Name}..."
    if ($Url -match "\?") {
        $pagedUrl = "${Url}&page=1&limit=2"
    } else {
        $pagedUrl = "${Url}?page=1&limit=2"
    }
    Write-Host "URL: $pagedUrl"
    
    try {
        $response = Invoke-RestMethod -Uri $pagedUrl -Method Get -Headers $headers
        
        if ($response.meta) {
            Write-Host "SUCCESS: Meta field found for $Name."
            Write-Host "Page: $($response.meta.page)"
            Write-Host "Limit: $($response.meta.limit)"
            Write-Host "Total: $($response.meta.total)"
            Write-Host "TotalPages: $($response.meta.total_pages)"
        } else {
            Write-Error "FAILURE: Meta field missing for $Name."
        }
    } catch {
        Write-Error "Request failed for ${Name}: $_"
    }
    Write-Host "----------------------------------------"
}

# Test Endpoints
Test-Pagination -Url $levelsUrl -Name "Levels"
Test-Pagination -Url $questionsUrl -Name "Questions"
Test-Pagination -Url $leaderboardUrl -Name "Leaderboard"
# Note: Crossword Questions require level_id, skipping for generic test or need to fetch a level first.

# Fetch a level ID for Crossword Questions test
try {
    $uri = "${levelsUrl}?limit=1"
    # Write-Host "Fetching levels from: $uri"
    $levels = Invoke-RestMethod -Uri $uri -Method Get -Headers $headers
    if ($levels.data.Count -gt 0) {
        $levelId = $levels.data[0].id
        $cqUrl = "$baseUrl/crosswords/questions?level_id=$levelId"
        Test-Pagination -Url $cqUrl -Name "Crossword Questions (Level $levelId)"
    } else {
        Write-Warning "No levels found, skipping Crossword Questions test."
    }
} catch {
    Write-Error "Failed to fetch levels for Crossword Questions test: $_"
}
