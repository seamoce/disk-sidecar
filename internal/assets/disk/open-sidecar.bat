@echo off
rem Desktop builds open their own window; CLI builds open the browser.
cd /d "%~dp0"
call sidecar.cmd
if errorlevel 1 pause
