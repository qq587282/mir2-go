@echo off
echo ====================================
echo 启动 M2Server 和测试客户端
echo ====================================

echo.
echo [1] 启动 M2Server...
start "M2Server" bin\m2server.exe

echo.
echo [2] 等待服务器启动...
timeout /t 3 /nobreak > nul

echo.
echo [3] 启动移动指令测试客户端...
bin\move_test.exe

echo.
echo ====================================
echo 测试完成，按任意键退出...
echo ====================================
pause > nul
