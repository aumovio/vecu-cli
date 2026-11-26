@echo off
:: Syntax needed to escape whitespace in current path. & is the call operator.
:: Unblock-File handles the error, when Windows treats the activate.ps1 as 'Remote'
start powershell -NoExit -Command "Unblock-File '%~dp0activate.ps1'; . '%~dp0activate.ps1'"
