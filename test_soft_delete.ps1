$ErrorActionPreference = "Stop"
$baseUrl = "http://localhost:8080"

# 1. Login
$adminUser = "admin_test_v4"
$password = "password123"
$loginBody = @{
    username = $adminUser
    password = $password
} | ConvertTo-Json

Write-Host "Logging in..."
try {
    $tokenResponse = Invoke-RestMethod -Uri "$baseUrl/auth/login" -Method Post -Body $loginBody -ContentType "application/json"
    $token = $tokenResponse.data.token
    $headers = @{ Authorization = "Bearer $token" }
} catch {
    Write-Host "Login failed. Trying to register..."
    # Register if login fails (e.g. fresh db)
    $registerBody = @{
        username = $adminUser
        password = $password
        role = "admin"
        api_key = "secret_key_soft_delete"
    } | ConvertTo-Json
    Invoke-RestMethod -Uri "$baseUrl/auth/register" -Method Post -Body $registerBody -ContentType "application/json"
    $tokenResponse = Invoke-RestMethod -Uri "$baseUrl/auth/login" -Method Post -Body $loginBody -ContentType "application/json"
    $token = $tokenResponse.data.token
    $headers = @{ Authorization = "Bearer $token" }
}

# 2. Create Level
Write-Host "Creating Level to delete..."
$levelBody = @{ name = "Soft Delete Test Level" } | ConvertTo-Json
$levelResponse = Invoke-RestMethod -Uri "$baseUrl/crosswords/levels" -Method Post -Body $levelBody -ContentType "application/json" -Headers $headers
$levelId = $levelResponse.data.id
Write-Host "Created Level ID: $levelId"

# 3. Delete Level
Write-Host "Deleting Level ID: $levelId"
Invoke-RestMethod -Uri "$baseUrl/crosswords/levels/$levelId" -Method Delete -Headers $headers
Write-Host "Level deleted."

# 4. Try to Get Level (Should fail with 404)
Write-Host "Verifying Level is gone from API..."
try {
    Invoke-RestMethod -Uri "$baseUrl/crosswords/levels/$levelId" -Method Get -Headers $headers
    Write-Host "ERROR: Level still accessible via API!"
    exit 1
} catch {
    if ($_.Exception.Response.StatusCode -eq [System.Net.HttpStatusCode]::NotFound) {
        Write-Host "SUCCESS: Level not found (404) via API."
    } else {
        Write-Host "ERROR: Unexpected status code: $($_.Exception.Response.StatusCode)"
        exit 1
    }
}
