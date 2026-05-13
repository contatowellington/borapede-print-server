@echo off
REM ============================================================
REM  Build do BoraPede Print Server (Go) para Windows x64
REM ============================================================
REM  Pré-requisitos:
REM    - Go 1.21+ instalado e no PATH
REM    - Inno Setup 6 instalado (para gerar o instalador)
REM ============================================================

set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0

echo [1/3] Baixando dependencias...
go mod tidy
if %ERRORLEVEL% NEQ 0 ( echo ERRO: go mod tidy falhou. & exit /b 1 )

echo [2/3] Compilando...
go build -ldflags="-s -w -H windowsgui" -o BoraPede.PrintAgent.exe .
if %ERRORLEVEL% NEQ 0 ( echo ERRO: build falhou. & exit /b 1 )

echo Build OK: BoraPede.PrintAgent.exe

REM Copia o ícone junto com o exe (necessário para a bandeja do sistema)
if exist "..\assistente-impressao-windows\src\BoraPede.PrintAgent\Assets\borapede.ico" (
    copy /Y "..\assistente-impressao-windows\src\BoraPede.PrintAgent\Assets\borapede.ico" "borapede.ico" >nul
    echo Icone copiado.
)

echo.
echo [3/3] Gerando instalador (requer Inno Setup)...
set INNO="C:\Program Files (x86)\Inno Setup 6\ISCC.exe"
if exist %INNO% (
    %INNO% installer\borapede.iss
    if %ERRORLEVEL% EQU 0 ( echo Instalador gerado em installer\Output\ ) else ( echo AVISO: Inno Setup retornou erro. )
) else (
    echo AVISO: Inno Setup nao encontrado. Instale em https://jrsoftware.org/isinfo.php
    echo        O executavel BoraPede.PrintAgent.exe foi gerado e pode ser distribuido diretamente.
)
