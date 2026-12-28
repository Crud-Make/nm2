# 076 — Google Drive do escritório na memória da IA

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido:** Thiago, 16/12/2026: conectar o Google Drive do Dr. Carlos para a IA ler os arquivos e guardar na memória do escritório.

## Objetivo e escopo
O admin conecta o Drive (OAuth do Google, escopo `drive.readonly`). A cada 5 min um job importa os arquivos novos ou
alterados para a base de conhecimento, com o nome `Drive · <pasta/sub/arquivo>` (até 120 caracteres, cortado no começo).
Mesmo padrão do Gmail (spec 067). Fora: escrever no Drive, Drives compartilhados.
**Desde 26/12/2026** só entram as pastas escolhidas (spec 089, item 4); sem pasta escolhida, nada é importado e a leitura por cursor saiu.

## Valor e medição
Elimina subir arquivo por arquivo na base: o que o escritório guarda no Drive vira memória sozinho.

## Dados
- `drive_contas`: uma por tenant; token cifrado (`plataforma/cifra`, tenant como dado associado); `cursor` = modifiedTime
  do último arquivo tratado; `erro = 'reconectar'` quando o Google revoga.
- `drive_arquivos (tenant_id, arquivo_id)`: versão tratada (`modificado_em`) e `fonte_id` (nulo = pulado).

## Contrato
`GET/DELETE /v1/conexoes/drive`, `POST /v1/conexoes/drive/autorizar`, `GET /v1/conexoes/drive/retorno` (admin; mesma forma do Gmail).
Env: `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` (os do Gmail) e `GOOGLE_DRIVE_MEMORIA_REDIRECT_URL` (o `GOOGLE_DRIVE_REDIRECT_URL` já é o retorno do Drive do MinutoNM, spec 066-I).

## Regras
- `files.list` com `trashed = false`, sem pastas, `modifiedTime > cursor`, `orderBy=modifiedTime`, 50 por rodada
  (https://developers.google.com/workspace/drive/api/reference/rest/v3/files/list).
- Binário por `alt=media`; Docs → `text/plain`, Planilhas → `text/csv`, Apresentações → `text/plain`; outros nativos
  são pulados (https://developers.google.com/workspace/drive/api/guides/ref-export-formats,
  https://developers.google.com/workspace/drive/api/guides/manage-downloads).
- Acima de 20 MB ou tipo que a base recusa (Word, Excel, zip...): registrado como pulado, não tenta de novo até mudar.
- Mesma versão (id + modifiedTime) nunca duplica; versão nova arquiva a fonte anterior e envia de novo.
- A fonte é assinada pelo admin mais antigo do escritório.
- **Desde 28/12/2026, arquivo que o Google recusa** (dono não deixa baixar, exportação acima de 10 MB, tipo que não
  exporta, arquivo marcado como perigoso): pulado com o motivo em português, e a rodada segue. Só volta quando o arquivo
  mudar ou pelo `nm drive-reprocessar`. A mensagem do Google não vai para o motivo nem para o log.
- **Desde 28/12/2026, limite por rodada:** 2.000 arquivos importados ou pulados por pasta; o já tratado não conta, então
  a pasta maior que isso entra em rodadas. Na importação pedida ao Caco, ele diz que ficou em parte e pede o link de novo.
- **Desde 28/12/2026, cada arquivo do Drive tem a própria fonte** (a identidade é o id do Drive): o segundo com o mesmo
  nome entra com " (2)" e mantém esse nome nas versões seguintes; a versão nova de um não toca na fonte do outro. O
  homônimo novo nasce com as marcas de acesso do primeiro. Fonte que não é de outro arquivo do Drive é reaproveitada.

## Critérios de aceitação
1. Dado o Drive conectado, quando um PDF novo entra, então em até 5 min ele está na base como `Drive · pasta/arquivo.pdf`.
2. Dado o arquivo já importado e sem mudança, quando o job roda, então nada novo entra (teste `TestPrecisaSoNovoOuAlterado`).
3. Dado um arquivo de 25 MB ou um formulário do Google, então ele é pulado (teste `TestImportavel`).
4. Dado o token revogado, então o card mostra `erro: reconectar` e a importação para.

## Cenários de falha
- Google fora do ar ou timeout (28/12/2026): o arquivo não é gravado como tratado e os próximos seguem; na quinta falha
  seguida a rodada para e tenta de novo na próxima. Limite de uso (429 ou 403 de limite): para na hora.
- Credencial revogada (401 / invalid_grant): `erro = reconectar`.
- Arquivo apagado entre a listagem e o download: ignorado.

## Agente integrado
**AI-Powered Feature.** O agente não ganha ferramenta nova (`x-agente: nao` nas rotas, conexão é humana): os arquivos
entram na base de conhecimento, que o chat interno e os agentes já consultam. Não pode escrever nem apagar no Drive
(escopo só leitura). Teste: critério 1 no ambiente com o Drive conectado.
