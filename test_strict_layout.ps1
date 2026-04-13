$ErrorActionPreference = "Stop"
$baseUrl = "http://localhost:8082"

# Register/Login
$adminUser = "admin_layout_debug_v4"
$password = "password123"

# Login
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

# Test 1: Words that DO intersect (Should Succeed)
Write-Host "`nTest 1: Intersecting Words (MERAH PUTIH, PANCASILA, 17 AGUSTUS)"
$payloadValid = @{
    levels = @(
        @{
            title = "Test Valid Intersection"
            questions = @(
                @{ number = 1; clue = "Bendera"; answer = "Merah Putih"; isAcross = $false; row = 0; col = 0 },
                @{ number = 2; clue = "Dasar Negara"; answer = "Pancasila"; isAcross = $false; row = 0; col = 0 },
                @{ number = 3; clue = "Hari Kemerdekaan"; answer = "17 Agustus"; isAcross = $false; row = 0; col = 0 }
            )
        }
    )
} | ConvertTo-Json -Depth 10

try {
    $response = Invoke-RestMethod -Uri "$baseUrl/crosswords/import" -Method Post -Body $payloadValid -ContentType "application/json" -Headers $headers
    Write-Host "Success: Valid words imported." -ForegroundColor Green
} catch {
    Write-Host "Error: Valid words failed to import: $($_.Exception.Message)" -ForegroundColor Red
    # Write-Host $_.ErrorDetails.Message
}

# Test 2: Words that DO NOT intersect (Should Fail)
Write-Host "`nTest 2: Non-Intersecting Words (APPLE, ZOO, KITE)"
# APPLE vs ZOO (no share). APPLE vs KITE (share E). ZOO vs KITE (no share).
# This might partially work if APPLE and KITE intersect.
# Let's try completely disjoint words: "APPLE", "BBC", "ZZZ"
# APPLE (A,P,L,E)
# BBC (B,C)
# ZZZ (Z)
# No common letters.

$payloadInvalid = @{
    levels = @(
        @{
            title = "Test Invalid Intersection"
            questions = @(
                @{ number = 1; clue = "Fruit"; answer = "APPLE"; isAcross = $false; row = 0; col = 0 },
                @{ number = 2; clue = "News"; answer = "BBC"; isAcross = $false; row = 0; col = 0 },
                @{ number = 3; clue = "Sleep"; answer = "ZZZ"; isAcross = $false; row = 0; col = 0 }
            )
        }
    )
} | ConvertTo-Json -Depth 10

try {
    $response = Invoke-RestMethod -Uri "$baseUrl/crosswords/import" -Method Post -Body $payloadInvalid -ContentType "application/json" -Headers $headers
    Write-Host "Unexpected Success: Invalid words imported!" -ForegroundColor Red
} catch {
    Write-Host "Expected Error: Invalid words failed to import as expected." -ForegroundColor Green
    # Write-Host $_
    Write-Host "Error Message: $($_.Exception.Message)"
    if ($_.Exception.Response) {
         $stream = $_.Exception.Response.GetResponseStream()
         $reader = New-Object System.IO.StreamReader($stream)
         $body = $reader.ReadToEnd()
         Write-Host "Response Body: $body"
    }
}
