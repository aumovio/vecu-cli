@echo off

echo Setting up vecu-tools environment...

for /f "usebackq tokens=2,*" %%A in (`reg query HKCU\Environment /v PATH`) do set my_user_path=%%B
setx Path "%~dp0bin;%~dp0vscode;%~dp0xpra;%my_user_path%"

echo ==============================
echo Paths added:
echo - %~dp0bin
echo - %~dp0vscode
echo - %~dp0xpra
echo ==============================

powershell -Command "Add-Content -Path $PROFILE -Value 'vecu completion powershell | Out-String | Invoke-Expression'"
echo Powershell autocompletion enabled for vecu Command

pause
