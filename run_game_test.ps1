$job = Start-Job -ScriptBlock {Set-Location D:\code\mir2-go; .\game_test.exe}
$result = Wait-Job $job -Timeout 30 | Receive-Job
Remove-Job $job -Force
Write-Output $result