# Mir2 客户端流程测试 - 简化版
$ErrorActionPreference = "SilentlyContinue"

$start = Get-Date
$failed = $false

Write-Host "=== Mir2 客户端流程测试 ===" -ForegroundColor Cyan
Write-Host "超时: 10秒`n" -ForegroundColor Gray

# 启动服务器
Write-Host "[1] 启动服务器..." -ForegroundColor Yellow
Start-Process ".\bin\loginsrv.exe" -WindowStyle Hidden
Start-Process ".\bin\rungate.exe" -WindowStyle Hidden
Start-Process ".\bin\m2server.exe" -WindowStyle Hidden
Start-Sleep 3

# 测试 LoginGate
Write-Host "[2] 测试 LoginGate (7000)..." -ForegroundColor Green
try {
    $c = [System.Net.Sockets.TcpClient]::new()
    $c.Connect("127.0.0.1", 7000)
    $c.ReceiveTimeout = 2000
    $s = $c.GetStream()
    $w = [System.IO.StreamWriter]::new($s)
    $w.Write("%N1/127.0.0.1$"); $w.Flush()
    Start-Sleep -Milliseconds 300
    $buf = [byte[]]::new(4096); $n = $s.Read($buf, 0, 4096)
    if ($n -gt 0) { Write-Host "    握手OK ($n bytes)" }
    $w.Write("#1$((Encode 107))!"); $w.Flush()
    Start-Sleep -Milliseconds 300
    $buf = [byte[]]::new(4096); $n = $s.Read($buf, 0, 4096)
    if ($n -gt 0) { Write-Host "    服务器列表OK ($n bytes)" }
    $c.Close()
    Write-Host "    PASS" -ForegroundColor Green
} catch {
    Write-Host "    FAIL: $_" -ForegroundColor Red
    $failed = $true
}

# 测试 RunGate -> M2Server
Write-Host "[3] 测试 RunGate->M2Server (7200)..." -ForegroundColor Green
try {
    $c = [System.Net.Sockets.TcpClient]::new()
    $c.Connect("127.0.0.1", 7200)
    $c.ReceiveTimeout = 2000
    $s = $c.GetStream()
    $buf = [byte[]]::new(4096); $n = $s.Read($buf, 0, 4096)
    if ($n -gt 0) { Write-Host "    SM_SERVERCONFIG ($n bytes)" }
    $w = [System.IO.StreamWriter]::new($s)
    $w.Write("#1$((Encode 100))!"); $w.Flush()
    Start-Sleep -Milliseconds 300
    $buf = [byte[]]::new(8192); $n = $s.Read($buf, 0, 8192)
    if ($n -gt 0) { Write-Host "    SM_QUERYCHR ($n bytes)" }
    $c.Close()
    Write-Host "    PASS" -ForegroundColor Green
} catch {
    Write-Host "    FAIL: $_" -ForegroundColor Red
    $failed = $true
}

# 清理进程
Write-Host "[4] 清理进程..." -ForegroundColor Yellow
Get-Process -Name "loginsrv","rungate","m2server" -EA SilentlyContinue | Stop-Process -Force

$elapsed = (Get-Date) - $start
Write-Host "`n=== 结果: $(if($failed){'FAIL'}else{'PASS'}) (耗时: $($elapsed.TotalSeconds)s) ==="
exit [int]$failed

function Encode($ident) {
    $data = @(0,0,0,0,$ident,0,0,0,0,0,0,0)
    $r = [System.Collections.Generic.List[byte]]::new()
    $buffer = 0; $bits = 0
    foreach ($b in $data) {
        $buffer = ($buffer -shl 8) -bor $b; $bits += 8
        while ($bits -ge 6) { $bits -= 6; $r.Add([byte]((($buffer -shr $bits) -band 0x3F) + 0x3C)) }
    }
    if ($bits -gt 0) { $r.Add([byte]((($buffer -shl (6 - $bits)) -band 0x3F) + 0x3C)) }
    return [System.Text.Encoding]::ASCII.GetString($r.ToArray())
}