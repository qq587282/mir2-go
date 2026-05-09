@echo off
chcp 65001 > nul
echo ====================================
echo  M2Server 移动指令测试
echo ====================================
echo.

echo [1] 启动 M2Server...
start "M2Server" bin\m2server.exe

echo.
echo [2] 等待服务器启动 (3秒)...
timeout /t 3 /nobreak > nul

echo.
echo [3] 运行移动指令测试客户端...
bin\move_test.exe

echo.
echo ====================================
echo 测试完成
echo ====================================
pause
