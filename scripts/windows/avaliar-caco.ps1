# Avaliação do CACO com o modelo real (spec 094), no Windows, para quem não programa.
# Precisa só do Docker Desktop aberto. Pede a chave de TESTE da Anthropic sem mostrá-la, grava num arquivo que só o seu
# usuário lê, roda a avaliação com dados sintéticos num banco descartável e, no fim (deu certo ou não), apaga a chave,
# os containers e o banco. O relatório fica em %USERPROFILE%\nm-eval-caco\saida.
# Uso (PowerShell, dentro da pasta do projeto):
#   powershell -ExecutionPolicy Bypass -File scripts\windows\avaliar-caco.ps1
#   powershell -ExecutionPolicy Bypass -File scripts\windows\avaliar-caco.ps1 -Limpar   (apaga tudo, inclusive o relatório)
param([switch]$Limpar)
$ErrorActionPreference = 'Stop'

$pasta = Join-Path $env:USERPROFILE 'nm-eval-caco'
$segredo = Join-Path $pasta 'segredo'
$saida = Join-Path $pasta 'saida'
$chave = Join-Path $segredo 'chave.txt'
$compose = Join-Path $PSScriptRoot 'compose-eval.yaml'
$env:NM_EVAL_PASTA = $pasta -replace '\\', '/'

function Derrubar {
    docker compose -f $compose down -v --remove-orphans 2>$null | Out-Null
}

if ($Limpar) {
    Derrubar
    if (Test-Path $pasta) { Remove-Item $pasta -Recurse -Force }
    Write-Host 'Pronto: containers, banco, cache e a pasta nm-eval-caco foram apagados.'
    exit 0
}

docker version *> $null
if ($LASTEXITCODE -ne 0) {
    Write-Host 'O Docker Desktop não está aberto. Abra o Docker Desktop, espere ficar verde e rode de novo.'
    exit 1
}

New-Item -ItemType Directory -Force -Path $segredo, $saida | Out-Null
# só o seu usuário lê a pasta do segredo
icacls $segredo /inheritance:r /grant:r "$($env:USERNAME):(OI)(CI)F" | Out-Null

$seguro = Read-Host 'Cole a chave de TESTE da Anthropic e aperte Enter (ela não aparece na tela)' -AsSecureString
$ponteiro = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($seguro)
try {
    $texto = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($ponteiro).Trim()
} finally {
    [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($ponteiro)
}
if ($texto.Length -lt 20) {
    Write-Host 'A chave parece incompleta. Nada foi rodado.'
    exit 1
}
[IO.File]::WriteAllText($chave, $texto, (New-Object Text.UTF8Encoding($false)))
$texto = $null

try {
    Write-Host 'Rodando a avaliação (a primeira vez baixa as imagens e pode levar uns 10 minutos)...'
    docker compose -f $compose up --abort-on-container-exit --exit-code-from avaliacao
    $resultado = $LASTEXITCODE
} finally {
    Remove-Item $chave -Force -ErrorAction SilentlyContinue
    Derrubar
}

Write-Host ''
Write-Host 'A chave foi apagada deste computador e o banco de teste foi destruído.'
Write-Host "Relatório: $saida\relatorio-eval-caco.md"
Write-Host "Registro completo: $saida\log-eval-caco.txt"
if ($resultado -ne 0) { Write-Host 'Houve falhas na avaliação: estão listadas no relatório e no registro.' }
Write-Host 'Lembre de revogar a chave no console da Anthropic quando terminar.'
exit $resultado
