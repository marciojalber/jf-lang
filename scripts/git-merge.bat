@echo off
setlocal enabledelayedexpansion
chcp 65001 >nul

if not "%~1" == "" goto :executar

echo No message infoed. Try:
echo scritps/git-merge "[MESSAGE]"
goto :fim

:executar
set user_text=%~1
git add .
git commit -m "%user_text%"
git push origin main

:fim
