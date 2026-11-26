@echo off

set "PATH=%~dp0bin;%~dp0vscode;%~dp0xpra;%PATH%"
set "KUBECONFIG=%USERPROFILE%\.vecu\cache\kubeconfig.yaml"

set PROMPT=(vecu-tools) $P$G

echo ==============================
echo Vecu Tools Environment activated
echo ==============================
echo Tools are ready! Use these commands:
echo - Visual Studio Code with Remote SSH plugin: `code`
echo - X Persistent Remote Applications: `xpra`
echo - DevSpace: `vecu-devspace`
echo - vecu-cli: `vecu`
