# Avaliação do CACO com o modelo real (spec 094), no Windows, para quem não programa.
# Precisa só do Docker Desktop aberto. Pede a chave de TESTE da Anthropic sem mostrá-la, grava num arquivo que só o seu
# usuário lê, roda a avaliação com dados sintéticos num banco descartável e, no fim (deu certo ou não), apaga a chave,
# os containers e o banco. O relatório fica em %USERPROFILE%\nm-eval-caco\saida.
# Uso (PowerShell, dentro da pasta do projeto):
#   powershell -ExecutionPolicy Bypass -File scripts\windows\avaliar-caco.ps1
#   powershell -ExecutionPolicy Bypass -File scripts\windows\avaliar-caco.ps1 -Fatos    (caminho novo da decisão 036)
#   powershell -ExecutionPolicy Bypass -File scripts\windows\avaliar-caco.ps1 -Limpar   (apaga tudo, inclusive o relatório)
param([switch]$Limpar, [switch]$Fatos)
$ErrorActionPreference = 'Stop'

$pasta = Join-Path $env:USERPROFILE 'nm-eval-caco'
$segredo = Join-Path $pasta 'segredo'
$saida = Join-Path $pasta 'saida'
$chave = Join-Path $segredo 'chave.txt'
$compose = Join-Path $PSScriptRoot 'compose-eval.yaml'
$env:NM_EVAL_PASTA = $pasta -replace '\\', '/'
# -Fatos liga o caminho novo (fatos pelo código) só dentro do container descartável; sem ele, o caminho de hoje.
$env:NM_CACO_FATOS = if ($Fatos) { 'todos' } else { '' }

# O docker escreve o progresso no stderr; com 'Stop' o Windows PowerShell 5.1 o trata como erro que encerra o
# script (rodada 2). Aqui o erro não para nada: o resultado é conferido pelo código de saída.
function Derrubar {
    $antes = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        docker compose -f $compose down -v --remove-orphans *> $null
        if ($LASTEXITCODE -ne 0) { Write-Host 'Aviso: o Docker não derrubou tudo. Rode de novo com -Limpar.' }
    } finally {
        $ErrorActionPreference = $antes
    }
}

# ApagarChave apaga a chave e confere que ela sumiu; se não sumiu, avisa com o caminho e devolve falso.
function ApagarChave {
    if (Test-Path $chave) { Remove-Item $chave -Force -ErrorAction Continue }
    if (Test-Path $chave) {
        Write-Host "ATENÇÃO: a chave NÃO foi apagada. Apague à mão: $chave e revogue a chave no console da Anthropic."
        return $false
    }
    return $true
}

if ($Limpar) {
    Derrubar
    if (Test-Path $pasta) { Remove-Item $pasta -Recurse -Force }
    if (-not (ApagarChave)) { exit 2 }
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
$resultado = 1
$chaveApagada = $false
try {
    # gravada dentro do try: se a gravação quebrar no meio, o finally apaga o que sobrou
    [IO.File]::WriteAllText($chave, $texto, (New-Object Text.UTF8Encoding($false)))
    $texto = $null
    Write-Host 'Rodando a avaliação (a primeira vez baixa as imagens e pode levar uns 10 minutos)...'
    Derrubar # banco novo e isolado: nada de container nem banco de uma rodada anterior
    docker compose -f $compose up --force-recreate --abort-on-container-exit --exit-code-from avaliacao
    $resultado = $LASTEXITCODE
} finally {
    # a chave sai primeiro e é conferida, mesmo que o Docker falhe depois
    $chaveApagada = ApagarChave
    Derrubar
}
$chaveApagada = ApagarChave # a segunda conferência vale: se a primeira falhou e esta apagou, a chave sumiu

Write-Host ''
if ($chaveApagada) { Write-Host 'A chave foi apagada deste computador (conferido) e o banco de teste foi destruído.' }
Write-Host "Relatório: $saida\relatorio-eval-caco.md"
Write-Host "Registro completo: $saida\log-eval-caco.txt"
if (-not $chaveApagada) { $resultado = 2 }
if ($resultado -ne 0) { Write-Host 'Houve falhas na avaliação: estão listadas no relatório e no registro.' }
Write-Host 'Lembre de revogar a chave no console da Anthropic quando terminar.'
exit $resultado
