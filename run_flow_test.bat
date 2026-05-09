@echo off
setlocal enabledelayedexpansion

echo ╔══════════════════════════════════════════════════════╗
echo ║         Mir2 客户端流程自动测试                      ║
echo ╚══════════════════════════════════════════════════════╝
echo.

set START_TIME=%time%
set FAILED=0

echo [1] 启动服务器...
cd /d D:\code\mir2-go\bin
start /b loginsrv.exe > nul 2>&1
timeout /t 2 /nobreak > nul
start /b rungate.exe > nul 2>&1
timeout /t 2 /nobreak > nul
start /b m2server.exe > nul 2>&1
timeout /t 2 /nobreak > nul

echo     LoginSrv, RunGate, M2Server 已启动
echo.

echo [2] 等待服务器初始化...
timeout /t 3 /nobreak > nul

echo [3] 运行客户端测试...
cd /d D:\code\mir2-go\bin
client_test.exe
if errorlevel 1 set FAILED=1

echo.
echo [4] 清理进程...
taskkill /f /im loginsrv.exe > nul 2>&1
taskkill /f /im rungate.exe > nul 2>&1
taskkill /f /im m2server.exe > nul 2>&1

echo.
echo ═══════════════════════════════════════════════════════
if !FAILED!==0 (
    echo ✅ 测试通过
) else (
    echo ❌ 测试失败
)

set END_TIME=%time%
echo 开始: !START_TIME!
echo 结束: !END_TIME!

pause
endlocal