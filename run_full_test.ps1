$ErrorActionPreference = "Stop"
$workDir = "D:\code\mir2-go"
$goExe = "D:\Program Files\go\bin\go.exe"

Write-Host "=== Kill old processes ==="
Get-Process -Name "main" -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Seconds 1

Write-Host "=== Start LoginSrv (15500) ==="
$loginSrvProc = Start-Process -FilePath $goExe -ArgumentList "run cmd/loginsrv/main.go" -WorkingDirectory $workDir -NoNewWindow -PassThru
Write-Host "LoginSrv PID: $($loginSrvProc.Id)"
Start-Sleep -Seconds 3

Write-Host "=== Start LoginGate (7000) ==="
$loginGateProc = Start-Process -FilePath $goExe -ArgumentList "run cmd/logingate/main.go" -WorkingDirectory $workDir -NoNewWindow -PassThru
Write-Host "LoginGate PID: $($loginGateProc.Id)"
Start-Sleep -Seconds 2

Write-Host "=== Start M2Server (16000) ==="
$m2Proc = Start-Process -FilePath $goExe -ArgumentList "run cmd/m2server/main.go" -WorkingDirectory $workDir -NoNewWindow -PassThru
Write-Host "M2Server PID: $($m2Proc.Id)"
Start-Sleep -Seconds 2

Write-Host "=== Start RunGate (7200) ==="
$rgProc = Start-Process -FilePath $goExe -ArgumentList "run cmd/rungate/main.go" -WorkingDirectory $workDir -NoNewWindow -PassThru
Write-Host "RunGate PID: $($rgProc.Id)"
Start-Sleep -Seconds 2

Write-Host "=== Check ports ==="
$ports = @(7000, 7100, 7200, 15500, 16000)
foreach ($p in $ports) {
    $conn = Get-NetTCPConnection -LocalPort $p -ErrorAction SilentlyContinue
    if ($conn) {
        Write-Host "Port $p : $($conn.State)"
    } else {
        Write-Host "Port $p : NOT LISTENING"
    }
}

Write-Host "=== Run test (15s timeout) ==="
$testOutput = & "$workDir\bin\rg_test.exe" 2>&1
Write-Host $testOutput

Write-Host ""
Write-Host "=== Cleanup ==="
$loginSrvProc | Stop-Process -Force -ErrorAction SilentlyContinue
$loginGateProc | Stop-Process -Force -ErrorAction SilentlyContinue
$m2Proc | Stop-Process -Force -ErrorAction SilentlyContinue
$rgProc | Stop-Process -Force -ErrorAction SilentlyContinue
Write-Host "Done"