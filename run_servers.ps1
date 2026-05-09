$ErrorActionPreference = "Stop"
$workDir = "D:\code\mir2-go"
$goExe = "D:\Program Files\go\bin\go.exe"

Write-Host "=== Starting all servers ==="

Write-Host "[1] LoginSrv (15500)"
$loginSrvProc = Start-Process -FilePath $goExe -ArgumentList "run cmd/loginsrv/main.go" -WorkingDirectory $workDir -NoNewWindow -PassThru
Write-Host "    PID: $($loginSrvProc.Id)"
Start-Sleep -Seconds 2

Write-Host "[2] M2Server (16000)"
$m2Proc = Start-Process -FilePath $goExe -ArgumentList "run cmd/m2server/main.go" -WorkingDirectory $workDir -NoNewWindow -PassThru
Write-Host "    PID: $($m2Proc.Id)"
Start-Sleep -Seconds 2

Write-Host "[3] LoginGate (7000)"
$loginGateProc = Start-Process -FilePath $goExe -ArgumentList "run cmd/logingate/main.go" -WorkingDirectory $workDir -NoNewWindow -PassThru
Write-Host "    PID: $($loginGateProc.Id)"
Start-Sleep -Seconds 2

Write-Host "[4] RunGate (7200)"
$rgProc = Start-Process -FilePath $goExe -ArgumentList "run cmd/rungate/main.go" -WorkingDirectory $workDir -NoNewWindow -PassThru
Write-Host "    PID: $($rgProc.Id)"
Start-Sleep -Seconds 2

Write-Host ""
Write-Host "=== Server Status ==="
Get-NetTCPConnection -LocalPort 7000,7200,15500,16000 -ErrorAction SilentlyContinue | Format-Table LocalPort,State,OwningProcess -AutoSize

Write-Host ""
Write-Host "Servers running. Press Ctrl+C to stop."
Write-Host ""

while ($true) {
    Start-Sleep -Seconds 5
    Write-Host "." -NoNewline
}