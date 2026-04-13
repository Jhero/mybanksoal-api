$ErrorActionPreference = "Stop"
$baseUrl = "http://localhost:8082"

# Login
$adminUser = "admin_layout_debug_v4"
$password = "password123"
$loginBody = @{
    username = $adminUser
    password = $password
} | ConvertTo-Json

try {
    $loginResponse = Invoke-RestMethod -Uri "$baseUrl/auth/login" -Method Post -Body $loginBody -ContentType "application/json"
    $token = $loginResponse.data.token
    Write-Host "Login successful, token acquired."
} catch {
    Write-Error "Login failed: $_"
    exit 1
}
$headers = @{ Authorization = "Bearer $token" }

# Test 1: Pancasila and Bung Hatta (Check if they intersect)
Write-Host "`nTest 1: Pancasila and Bung Hatta"
$payload = @{
    levels = @(
        @{
            title = "Test Pancasila Bung Hatta"
            questions = @(
                @{ number = 1; clue = "Dasar Negara"; answer = "Pancasila"; isAcross = $false; row = 0; col = 0 },
                @{ number = 2; clue = "Wakil Presiden Pertama"; answer = "Bung Hatta"; isAcross = $false; row = 0; col = 0 }
            )
        }
    )
} | ConvertTo-Json -Depth 10

try {
    $response = Invoke-RestMethod -Uri "$baseUrl/crosswords/import" -Method Post -Body $payload -ContentType "application/json" -Headers $headers
    Write-Host "Success: Pancasila and Bung Hatta intersected and imported." -ForegroundColor Green
    
    # Fetch details to show layout
    $levels = (Invoke-RestMethod -Uri "$baseUrl/crosswords/levels?limit=100" -Method Get -Headers $headers).data
    $level = $levels | Where-Object { $_.name -eq "Test Pancasila Bung Hatta" } | Select-Object -Last 1
    if ($level) {
        $fullLevel = (Invoke-RestMethod -Uri "$baseUrl/crosswords/levels/$($level.id)" -Method Get -Headers $headers).data
        $fullLevel.questions | Format-Table number, answer, row, col, isAcross
    }
} catch {
    Write-Host "Error: Failed to import (No intersection?): $($_.Exception.Message)" -ForegroundColor Yellow
    if ($_.Exception.Response) {
         $stream = $_.Exception.Response.GetResponseStream()
         $reader = New-Object System.IO.StreamReader($stream)
         $body = $reader.ReadToEnd()
         Write-Host "Response Body: $body"
    }
}

# Test 2: Explicit Non-Intersecting Words (Should Error)
Write-Host "`nTest 2: Non-Intersecting Words (Should Fail)"
$payloadFail = @{
    levels = @(
        @{
            title = "Test Fail Intersection"
            questions = @(
                @{ number = 1; clue = "A"; answer = "AAAA"; isAcross = $false; row = 0; col = 0 },
                @{ number = 2; clue = "B"; answer = "BBBB"; isAcross = $false; row = 0; col = 0 }
            )
        }
    )
} | ConvertTo-Json -Depth 10

try {
    Invoke-RestMethod -Uri "$baseUrl/crosswords/import" -Method Post -Body $payloadFail -ContentType "application/json" -Headers $headers
    Write-Host "Unexpected Success: Invalid words imported!" -ForegroundColor Red
} catch {
    Write-Host "Expected Error: Invalid words rejected." -ForegroundColor Green
    if ($_.Exception.Response) {
         $stream = $_.Exception.Response.GetResponseStream()
         $reader = New-Object System.IO.StreamReader($stream)
         $body = $reader.ReadToEnd()
         Write-Host "Response Body: $body"
    }
}
