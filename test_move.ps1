# Mir2-Go Move Test Script
# This script tests the movement commands after fixes

Write-Host "=== M2Server 移动指令测试 ===" -ForegroundColor Cyan
Write-Host ""

# Start M2Server in background
Write-Host "[1] 启动 M2Server..." -ForegroundColor Yellow
$env:GOOS = "windows"
$proc = Start-Process -FilePath "bin\m2server.exe" -PassThru -WindowStyle Normal

Write-Host "    M2Server PID: $($proc.Id)"
Write-Host ""

# Wait for server to start
Write-Host "[2] 等待服务器启动 (3秒)..." -ForegroundColor Yellow
Start-Sleep -Seconds 3

# Run move test
Write-Host "[3] 运行移动指令测试客户端..." -ForegroundColor Yellow
Write-Host ""

# Kill any existing process on the test port first
$testConn = Test-NetConnection -ComputerName "127.0.0.1" -Port 16000 -WarningAction SilentlyContinue
if ($testConn.TcpTestSucceeded) {
    Write-Host "    服务器已启动，开始测试..." -ForegroundColor Green
    & "bin\move_test.exe"
} else {
    Write-Host "    服务器未启动，测试终止" -ForegroundColor Red
}

Write-Host ""
Write-Host "[4] 关闭 M2Server..." -ForegroundColor Yellow
if (!$proc.HasExited) {
    Stop-Process -Id $proc.Id -Force -ErrorAction SilentlyContinue
    Write-Host "    M2Server 已关闭" -ForegroundColor Green
}

Write-Host ""
Write-Host "=== 测试完成 ===" -ForegroundColor Cyan
