# Script PowerShell para gerar código Go a partir de arquivos protobuf
# Requisitos:
#   - protoc (Protocol Buffer Compiler)
#   - protoc-gen-go (Go plugin para protoc)
#   - protoc-gen-go-grpc (gRPC plugin para protoc)

param(
    [switch]$Install,
    [switch]$Clean
)

$ErrorActionPreference = "Stop"

# Cores para output
$RED = "`e[31m"
$GREEN = "`e[32m"
$YELLOW = "`e[33m"
$NC = "`e[0m"

function Write-ColorOutput($ForegroundColor, $Message) {
    $fc = $host.UI.RawUI.ForegroundColor
    $host.UI.RawUI.ForegroundColor = $ForegroundColor
    Write-Output $Message
    $host.UI.RawUI.ForegroundColor = $fc
}

# Diretórios - usar diretório atual de trabalho
$RootDir = $PWD
if ($PSScriptRoot) {
    $ScriptParent = Split-Path -Parent $PSScriptRoot
    $PossibleRoot = Split-Path -Parent $ScriptParent
    if (Test-Path (Join-Path $PossibleRoot "api\proto")) {
        $RootDir = $PossibleRoot
    }
}
$ProtoDir = Join-Path $RootDir "api\proto"
$GeneratedDir = Join-Path $RootDir "api\generated\go"
$GoPath = $env:GOPATH
if (-not $GoPath) {
    $GoPath = Join-Path $env:USERPROFILE "go"
}

# Função para verificar se comando existe
function Test-Command($Command) {
    $null = Get-Command $Command -ErrorAction SilentlyContinue
    return $?
}

# Instalar plugins Go
if ($Install) {
    Write-ColorOutput Yellow "Instalando plugins Go para protobuf..."
    
    if (-not (Test-Command "go")) {
        Write-ColorOutput Red "✗ Go não está instalado ou não está no PATH"
        exit 1
    }
    
    Write-ColorOutput Yellow "Instalando protoc-gen-go..."
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
    if ($LASTEXITCODE -ne 0) {
        Write-ColorOutput Red "✗ Falha ao instalar protoc-gen-go"
        exit 1
    }
    
    Write-ColorOutput Yellow "Instalando protoc-gen-go-grpc..."
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
    if ($LASTEXITCODE -ne 0) {
        Write-ColorOutput Red "✗ Falha ao instalar protoc-gen-go-grpc"
        exit 1
    }
    
    Write-ColorOutput Green "✓ Plugins instalados com sucesso"
    exit 0
}

# Limpar arquivos gerados
if ($Clean) {
    Write-ColorOutput Yellow "Limpando arquivos gerados..."
    if (Test-Path $GeneratedDir) {
        Remove-Item -Path $GeneratedDir -Recurse -Force
        Write-ColorOutput Green "✓ Arquivos gerados removidos"
    } else {
        Write-ColorOutput Yellow "Nenhum arquivo gerado encontrado"
    }
    exit 0
}

# Verificar protoc
if (-not (Test-Command "protoc")) {
    Write-ColorOutput Red "✗ protoc não encontrado no PATH"
    Write-ColorOutput Yellow "Instale o protoc de: https://github.com/protocolbuffers/protobuf/releases"
    Write-ColorOutput Yellow "Ou execute: .\scripts\generate-proto.ps1 -Install"
    exit 1
}

# Verificar plugins
$ProtocGenGo = Join-Path $GoPath "bin\protoc-gen-go.exe"
if (-not (Test-Path $ProtocGenGo)) {
    $ProtocGenGo = Join-Path $GoPath "bin\protoc-gen-go"
}
if (-not (Test-Path $ProtocGenGo)) {
    Write-ColorOutput Yellow "⚠ protoc-gen-go não encontrado. Instalando..."
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
    if ($LASTEXITCODE -ne 0) {
        Write-ColorOutput Red "✗ Falha ao instalar protoc-gen-go"
        exit 1
    }
}

$ProtocGenGoGrpc = Join-Path $GoPath "bin\protoc-gen-go-grpc.exe"
if (-not (Test-Path $ProtocGenGoGrpc)) {
    $ProtocGenGoGrpc = Join-Path $GoPath "bin\protoc-gen-go-grpc"
}
if (-not (Test-Path $ProtocGenGoGrpc)) {
    Write-ColorOutput Yellow "⚠ protoc-gen-go-grpc não encontrado. Instalando..."
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
    if ($LASTEXITCODE -ne 0) {
        Write-ColorOutput Red "✗ Falha ao instalar protoc-gen-go-grpc"
        exit 1
    }
}

# Adicionar Go bin ao PATH se necessário
$GoBinPath = Join-Path $GoPath "bin"
if ($env:Path -notlike "*$GoBinPath*") {
    $env:Path += ";$GoBinPath"
}

# Verificar diretório proto
if (-not (Test-Path $ProtoDir)) {
    Write-ColorOutput Red "✗ Diretório proto não encontrado: $ProtoDir"
    exit 1
}

# Criar diretório de saída
if (-not (Test-Path $GeneratedDir)) {
    New-Item -ItemType Directory -Path $GeneratedDir -Force | Out-Null
}

Write-ColorOutput Cyan "========================================"
Write-ColorOutput Cyan "Geração de código Protobuf/gRPC"
Write-ColorOutput Cyan "========================================"
Write-ColorOutput "" ""

# Obter arquivos .proto
$ProtoFiles = Get-ChildItem -Path $ProtoDir -Filter "*.proto"
if ($ProtoFiles.Count -eq 0) {
    Write-ColorOutput Red "✗ Nenhum arquivo .proto encontrado em $ProtoDir"
    exit 1
}

Write-ColorOutput Yellow "Arquivos .proto encontrados: $($ProtoFiles.Count)"
foreach ($file in $ProtoFiles) {
    Write-ColorOutput Gray "  - $($file.Name)"
}
Write-ColorOutput "" ""

# Gerar código para cada arquivo
$SuccessCount = 0
$FailCount = 0

foreach ($ProtoFile in $ProtoFiles) {
    $ProtoName = $ProtoFile.BaseName
    Write-ColorOutput Yellow "Gerando código para $ProtoName..."
    
    # Determinar package name do proto
    $ProtoContent = Get-Content $ProtoFile.FullName -Raw
    if ($ProtoContent -match 'package\s+(\w+\.\w+)') {
        $PackageName = $Matches[1]
        $PackageParts = $PackageName.Split('.')
        $ServiceName = $PackageParts[0]
        $Version = $PackageParts[1]
    } else {
        Write-ColorOutput Red "✗ Não foi possível determinar package de $ProtoName"
        $FailCount++
        continue
    }
    
    $OutputDir = Join-Path $GeneratedDir "$ServiceName\$Version"
    if (-not (Test-Path $OutputDir)) {
        New-Item -ItemType Directory -Path $OutputDir -Force | Out-Null
    }
    
    # Executar protoc
    $ProtocArgs = @(
        "--proto_path=$ProtoDir",
        "--proto_path=$env:USERPROFILE\.ecosistema-claude\ferramentas\protobuf\include",
        "--go_out=$GeneratedDir",
        "--go_opt=paths=source_relative",
        "--go-grpc_out=$GeneratedDir",
        "--go-grpc_opt=paths=source_relative",
        $ProtoFile.FullName
    )
    
    try {
        & protoc $ProtocArgs
        if ($LASTEXITCODE -eq 0) {
            Write-ColorOutput Green "  ✓ $ProtoName gerado com sucesso"
            $SuccessCount++
        } else {
            Write-ColorOutput Red "  ✗ Falha ao gerar $ProtoName"
            $FailCount++
        }
    } catch {
        Write-ColorOutput Red "  ✗ Erro ao gerar $ProtoName`: $($_.Exception.Message)"
        $FailCount++
    }
}

Write-ColorOutput "" ""
Write-ColorOutput Cyan "========================================"
if ($FailCount -eq 0) {
    Write-ColorOutput Green "✓ Geração concluída com sucesso!"
    Write-ColorOutput Green "  Arquivos gerados: $SuccessCount"
    Write-ColorOutput "" ""
    Write-ColorOutput Yellow "Próximos passos:"
    Write-ColorOutput Gray "  1. Execute: go mod tidy"
    Write-ColorOutput Gray "  2. Atualize os gRPC servers com os tipos gerados"
    Write-ColorOutput Gray "  3. Execute: go build ./..."
} else {
    Write-ColorOutput Red "✗ Geração concluída com erros"
    Write-ColorOutput Yellow "  Sucessos: $SuccessCount"
    Write-ColorOutput Red "  Falhas: $FailCount"
    exit 1
}
Write-ColorOutput Cyan "========================================"

