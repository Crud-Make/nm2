# Validação dos 573 registros históricos (spec 094, Fase 3), no Windows, para quem não programa.
#
# Como usar:
#   1. Copie o arquivo base_historica_573_metadados.jsonl para a pasta %USERPROFILE%\nm-fase3\entrada
#      (crie a pasta se ela não existir; o script nunca copia, move nem apaga o seu arquivo).
#   2. Abra o Docker Desktop e espere ficar verde.
#   3. No PowerShell, dentro da pasta do projeto, rode:
#        powershell -ExecutionPolicy Bypass -File scripts\windows\validar-573.ps1
#
# Outras formas:
#   ... validar-573.ps1 -Arquivo D:\outra\pasta\arquivo.jsonl   (usa o arquivo de outro lugar)
#   ... validar-573.ps1 -Limpar                                 (apaga o relatório, os containers e o cache)
#
# O que acontece: confere tamanho, SHA256 e MD5 do arquivo antes de subir qualquer container; compila o validador
# (só esta etapa usa a internet, e ela não vê o arquivo); roda a validação num banco descartável, numa rede sem saída
# para a internet, sem modelo de IA; e no fim (deu certo ou não) destrói os containers e o banco.
# O relatório e o registro ficam em %USERPROFILE%\nm-fase3\saida.
param([string]$Arquivo = '', [switch]$Limpar)
$ErrorActionPreference = 'Stop'

# Valores de referência dos 573 (ponto de controle, seção 2)
$refBytes = 293849
$refSha256 = '024fa73496ff946a8e969bb19605cc2aec3e67f39c385b24bb3a079fddd5d425'
$refMd5 = 'fab299ff885076cb2d3b852a6bedc4a2'

$pasta = Join-Path $env:USERPROFILE 'nm-fase3'
$entrada = Join-Path $pasta 'entrada'
$saida = Join-Path $pasta 'saida'
$relatorio = Join-Path $saida 'relatorio-fase3.md'
$log = Join-Path $saida 'log-fase3.txt'
$compose = Join-Path $PSScriptRoot 'compose-fase3.yaml'
$projeto = (Resolve-Path (Join-Path $PSScriptRoot '..\..')).Path
if ($Arquivo -eq '') { $Arquivo = Join-Path $entrada 'base_historica_573_metadados.jsonl' }

# Só os valores de referência valem aqui: nada de trocar o esperado por variável.
foreach ($v in 'NM_FASE3_SHA256', 'NM_FASE3_MD5', 'NM_FASE3_BYTES', 'NM_FASE3_REGISTROS') {
    Remove-Item "Env:$v" -ErrorAction SilentlyContinue
}

# O docker escreve o progresso no stderr; com 'Stop' o Windows PowerShell 5.1 o trata como erro que encerra o
# script. Nas chamadas ao docker o erro não para nada: o resultado é conferido pelo código de saída.
# Out-Host manda o progresso para a tela: sem ele, a saída do docker viraria o retorno da função.
function Compose {
    $antes = $ErrorActionPreference
    $ErrorActionPreference = 'Continue'
    try {
        docker compose -f $compose @args | Out-Host
        return [int]$LASTEXITCODE
    } finally {
        $ErrorActionPreference = $antes
    }
}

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

# O compose exige as duas pastas mesmo para derrubar; aqui elas só apontam, nada é montado.
$env:NM_FASE3_SAIDA = $saida -replace '\\', '/'
$env:NM_FASE3_ARQUIVO_HOST = $Arquivo -replace '\\', '/'

if ($Limpar) {
    Derrubar
    if (Test-Path $saida) { Remove-Item $saida -Recurse -Force }
    Write-Host 'Pronto: relatório, containers, banco e cache foram apagados. O arquivo de entrada não foi tocado.'
    exit 0
}

New-Item -ItemType Directory -Force -Path $entrada, $saida | Out-Null
# só o seu usuário lê a pasta nm-fase3 (entrada e saída)
icacls $pasta /inheritance:r /grant:r "$($env:USERNAME):(OI)(CI)F" | Out-Null

if (-not (Test-Path -LiteralPath $Arquivo -PathType Leaf)) {
    Write-Host "Não achei o arquivo: $Arquivo"
    Write-Host "Copie o arquivo para a pasta $entrada e rode de novo."
    exit 1
}
$Arquivo = (Resolve-Path -LiteralPath $Arquivo).Path
$env:NM_FASE3_ARQUIVO_HOST = $Arquivo -replace '\\', '/'
# Dentro da pasta do projeto o arquivo ficaria visível para a etapa que tem internet e poderia ir parar no Git.
if ($Arquivo.StartsWith($projeto + '\', [StringComparison]::OrdinalIgnoreCase)) {
    Write-Host 'O arquivo está dentro da pasta do projeto. Tire-o de lá (ele não pode ir para o GitHub),'
    Write-Host "coloque em $entrada e rode de novo. Nada foi rodado."
    exit 1
}

# Confere o arquivo antes de qualquer container: tamanho, SHA256 e MD5 (Get-FileHash só lê).
Write-Host 'Conferindo o arquivo (tamanho, SHA256 e MD5)...'
$bytes = (Get-Item -LiteralPath $Arquivo).Length
$sha256 = (Get-FileHash -LiteralPath $Arquivo -Algorithm SHA256).Hash.ToLowerInvariant()
$md5 = (Get-FileHash -LiteralPath $Arquivo -Algorithm MD5).Hash.ToLowerInvariant()
$confere = $true
if ($bytes -ne $refBytes) { Write-Host "Tamanho diferente: $bytes bytes (esperado $refBytes)."; $confere = $false }
if ($sha256 -ne $refSha256) { Write-Host 'SHA256 diferente do esperado.'; $confere = $false }
if ($md5 -ne $refMd5) { Write-Host 'MD5 diferente do esperado.'; $confere = $false }
if (-not $confere) {
    Write-Host 'O arquivo não é o mesmo que foi conferido. Nada foi rodado.'
    exit 1
}
Write-Host 'Arquivo confere: tamanho, SHA256 e MD5 iguais à referência.'

docker version *> $null
if ($LASTEXITCODE -ne 0) {
    Write-Host 'O Docker Desktop não está aberto. Abra o Docker Desktop, espere ficar verde e rode de novo.'
    exit 1
}

# relatório de uma rodada anterior não pode passar por resultado desta
Remove-Item $relatorio, $log -Force -ErrorAction SilentlyContinue

$resultado = 1
$compilou = $false
try {
    Derrubar # banco novo e isolado: nada de container nem banco de uma rodada anterior
    Write-Host 'Preparando o validador (a primeira vez baixa as imagens e pode levar uns 10 minutos)...'
    if ((Compose run --rm -T compilar) -eq 0) {
        $compilou = $true
        Write-Host 'Validando os registros num banco descartável, sem internet...'
        $resultado = Compose run --rm -T validar
    }
} finally {
    Derrubar
}

# o arquivo tem de continuar igual ao que entrou
$depois = (Get-FileHash -LiteralPath $Arquivo -Algorithm SHA256).Hash.ToLowerInvariant()
if ($depois -ne $sha256) {
    Write-Host 'ATENÇÃO: o arquivo mudou durante a validação. Não use esta cópia e avise o time.'
    $resultado = 2
}

Write-Host ''
Write-Host 'Os containers e o banco de teste foram destruídos. O arquivo continua onde estava, sem alteração.'
if (-not $compilou) {
    Write-Host 'Não deu para preparar o validador (precisa de internet nesta etapa). Confira a internet e rode de novo.'
} elseif ($resultado -eq 0) {
    Write-Host 'APROVADO: os 573 conferem.'
} else {
    Write-Host "REPROVADO: veja o relatório em $relatorio"
}
Write-Host "Relatório: $relatorio"
Write-Host "Registro completo: $log"
exit $resultado
