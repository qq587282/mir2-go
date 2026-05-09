$ErrorActionPreference = "Stop"
$workDir = "D:\code\mir2-go"

Write-Host "=== Kill old processes ==="
Get-Process -Name "main" -ErrorAction SilentlyContinue | Stop-Process -Force
Start-Sleep -Seconds 1

Write-Host "=== Start M2Server ==="
$m2Proc = Start-Process -FilePath "D:\Program Files\go\bin\go.exe" -ArgumentList "run cmd/m2server/main.go" -WorkingDirectory $workDir -NoNewWindow -PassThru -RedirectStandardOutput "$workDir\m2server.log" -RedirectStandardError "$workDir\m2server_err.log"
Write-Host "M2Server PID: $($m2Proc.Id)"
Start-Sleep -Seconds 2

Write-Host "=== Start RunGate ==="
$rgProc = Start-Process -FilePath "D:\Program Files\go\bin\go.exe" -ArgumentList "run cmd/rungate/main.go" -WorkingDirectory $workDir -NoNewWindow -PassThru -RedirectStandardOutput "$workDir\rungate.log" -RedirectStandardError "$workDir\rungate_err.log"
Write-Host "RunGate PID: $($rgProc.Id)"
Start-Sleep -Seconds 2

Write-Host "=== Run test (10s timeout) ==="
$testJob = Start-Job -ScriptBlock {
    param($workDir)
    Set-Location $workDir
    & "D:\Program Files\go\bin\go.exe" run cmd/rg_test/main.go 2>&1
} -ArgumentList $workDir

$completed = Wait-Job -Job $testJob -Timeout 10
if ($completed) {
    $result = Receive-Job -Job $testJob
    Write-Host $result
} else {
    Write-Host "[TIMEOUT] Test not completed"
    Stop-Job -Job $testJob
}
Remove-Job -Job $testJob -Force

Write-Host ""
Write-Host "=== Cleanup ==="
$m2Proc | Stop-Process -Force -ErrorAction SilentlyContinue
$rgProc | Stop-Process -Force -ErrorAction SilentlyContinue
Write-Host "Done"
