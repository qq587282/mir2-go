@echo off
echo ╔══════════════════════════════════════════════════════╗
echo ║         Mir2 服务器快速启动                        ║
echo ╚══════════════════════════════════════════════════════╝
echo.

echo [1] 启动 LoginSrv (15500)...
start "LoginSrv" cmd /k "D:\code\mir2-go\loginsrv.exe"
timeout /n 1 /t 2 >nul

echo [2] 启动 RunGate (7000)...
start "RunGate" cmd /k "D:\code\mir2-go\rungate.exe"
timeout /n 1 /t 2 >nul

echo [3] 启动 M2Server (16000)...
start "M2Server" cmd /k "D:\code\mir2-go\m2server.exe"
timeout /n 1 /t 2 >nul

echo.
echo 所有服务器已启动！
echo.
echo 提示: 使用 mir2_test.exe 进行完整测试
pause