$ErrorActionPreference = "Stop"
$baseUrl = "http://localhost:8082"

# Register/Login
$adminUser = "admin_layout_debug_v4"
$password = "password123"
$registerBody = @{
    username = $adminUser
    password = $password
    role = "admin"
    api_key = "secret_key_v4_debug"
} | ConvertTo-Json

try {
    $null = Invoke-RestMethod -Uri "$baseUrl/auth/register" -Method Post -Body $registerBody -ContentType "application/json"
} catch {
    Write-Host "Registration failed or user exists: $_"
}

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

# Import Payload
$payload = @{
    levels = @(
        @{
            title = "Indonesia Merdeka"
            questions = @(
                @{ number = 1; clue = "Bendera"; answer = "Merah Putih"; isAcross = $false; row = 0; col = 0 },
                @{ number = 2; clue = "Dasar Negara"; answer = "Pancasila"; isAcross = $false; row = 0; col = 0 },
                @{ number = 3; clue = "Hari Kemerdekaan"; answer = "17 Agustus"; isAcross = $false; row = 0; col = 0 }
            )
        }
    )
} | ConvertTo-Json -Depth 10

Write-Host "Sending payload..."
Invoke-RestMethod -Uri "$baseUrl/crosswords/import" -Method Post -Body $payload -ContentType "application/json" -Headers $headers

# Verify
Write-Host "Verifying..."
$levels = (Invoke-RestMethod -Uri "$baseUrl/crosswords/levels?limit=100" -Method Get -Headers $headers).data
$level = $levels | Where-Object { $_.name -eq "Indonesia Merdeka" } | Select-Object -Last 1

if ($level) {
    $fullLevel = (Invoke-RestMethod -Uri "$baseUrl/crosswords/levels/$($level.id)" -Method Get -Headers $headers).data
    $fullLevel.questions | Format-Table number, answer, row, col, isAcross
} else {
    Write-Error "Level not found"
}
