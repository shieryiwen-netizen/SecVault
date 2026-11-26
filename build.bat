@echo off
REM SecVault 一键打包：无控制台单文件 exe（含图标/版本信息）
REM 本机 GOPATH 被配置为 C:\Program Files\Go（不可写），这里覆盖到用户目录
set GOPATH=%USERPROFILE%\go
set GOMODCACHE=%USERPROFILE%\go\pkg\mod
cd /d "%~dp0"

REM Wails 应用必须带 desktop,production 构建标签，否则运行时会报错
REM 图标/版本信息/清单来自 winres.json 生成的 rsrc_windows_*.syso（随 go build 自动嵌入）
go build -tags desktop,production -trimpath -ldflags "-s -w -H windowsgui" -o build\bin\SecVault.exe .
if %errorlevel% neq 0 (
    echo 构建失败
    pause
    exit /b 1
)
echo 构建完成: build\bin\SecVault.exe
pause

REM 修改图标（build\icon.png）或 winres.json 后重新生成资源：
REM 注意：图标必须放在资源 ID 3（Wails 源码 AppIconID=3），否则窗口/任务栏不显示图标
REM %USERPROFILE%\go\bin\go-winres.exe make --in winres.json
