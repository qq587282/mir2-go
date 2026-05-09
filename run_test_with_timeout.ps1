$job = Start-Job -ScriptBlock {D:\code\mir2-go\bin\auto_test.exe}
$result = Wait-Job $job -Timeout 15 | Receive-Job
Remove-Job $job -Force
Write-Output $result