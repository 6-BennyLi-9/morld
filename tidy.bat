@echo off
chcp 65001 >nul

setlocal

cd /d "%~dp0"

for %%D in (logs bin) do (
    if exist "%%D\" (
        rd /s /q "%%D"
        echo rm dir %%D
    )
)

for %%F in (morld.exe) do (
    if exist "%%F" (
        del /f /q "%%F"
        echo rm file %%F
    )
)

echo finished
endlocal
