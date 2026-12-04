# 작업 스케줄러에 jipbot을 등록한다 (로그온할 때 켜져서 계속 돈다). 이미 있으면 덮어쓴다.
# 관리자 권한 PowerShell에서:  powershell -ExecutionPolicy Bypass -File scripts\install-jipbot.ps1
# 먼저 빌드:  go build -ldflags -H=windowsgui -o bin\jipbot.exe .\cmd\jipbot
# 환경변수 JIPWATCH_TELEGRAM_TOKEN, JIPWATCH_TELEGRAM_CHAT 은 사용자 환경변수로 미리 넣어 둔다.
$root = Split-Path -Parent $PSScriptRoot
$exe = "$root\bin\jipbot.exe"
if (-not (Test-Path $exe)) {
    Write-Host "bin\jipbot.exe 가 없다. 먼저 빌드한다" -ForegroundColor Red
    exit 1
}
foreach ($v in "JIPWATCH_TELEGRAM_TOKEN", "JIPWATCH_TELEGRAM_CHAT") {
    if (-not [Environment]::GetEnvironmentVariable($v, "User")) {
        Write-Host "사용자 환경변수 $v 가 없다 (텔레그램 대신 로그에만 쓴다)" -ForegroundColor Yellow
    }
}

schtasks /Create /F /TN "jipwatch\jipbot" /TR "`"$exe`" -log `"$root\logs\jipbot.log`"" /SC ONLOGON
if ($LASTEXITCODE -ne 0) {
    Write-Host "실패 (관리자 권한 PowerShell인지 확인)" -ForegroundColor Red
    exit 1
}

# 기본값은 72시간 뒤 강제 종료, 배터리면 안 켜짐. tradebot 봇과 같게 풀어 준다.
$s = New-ScheduledTaskSettingsSet -ExecutionTimeLimit ([TimeSpan]::Zero) -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable
Set-ScheduledTask -TaskPath "\jipwatch\" -TaskName "jipbot" -Settings $s | Out-Null

Write-Host "등록 완료. 지금 켜기: schtasks /Run /TN jipwatch\jipbot" -ForegroundColor Green
Write-Host "로그: $root\logs\jipbot.log  (보기: Get-Content -Encoding UTF8 -Tail 30 logs\jipbot.log)"
