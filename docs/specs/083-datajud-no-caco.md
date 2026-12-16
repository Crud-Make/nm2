# 083 — DataJud no Caco

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido:** "liga o datajud no caco" (16/12/2026)

## Objetivo
O agente da controladoria (Caco no chat da equipe) consulta a API Pública do DataJud (CNJ) pelo número CNJ:
classe, órgão julgador, assuntos e as últimas movimentações com data. Elimina a consulta manual ao site do tribunal.

## Integração
- `POST https://api-publica.datajud.cnj.jus.br/api_publica_<tribunal>/_search`, `Authorization: APIKey <chave>`
  (datajud-wiki.cnj.jus.br/api-publica/acesso e /endpoints). Busca `match` em `numeroProcesso` (20 dígitos).
- Tribunal deduzido dos segmentos J.TR do número (estadual e eleitoral pela ordem das UFs; TRF, TRT, TST, TSE, STJ, STM, TJM).
- Chave em env `DATAJUD_API_KEY` (é a chave pública da wiki, mas nunca no código nem no log); vazia, a ferramenta não aparece.
- Timeout de 15 s; não encontrado, número inválido e tribunal fora da API viram resposta clara ao modelo.

## Agente integrado
- **Tipo:** AI-Powered Feature. Ferramenta `consultar_processo_datajud(numeroCnj)` no agente da controladoria.
- Só leitura: não altera andamentos. Processo de uma pasta com movimentação nova no DataJud que a pasta não tem:
  o agente registra pendência `divergencia` (ferramenta `registrar_pendencia` existente).
- Não pode: gravar andamento, mudar pasta, apagar nada.
- Teste: `plataforma/datajud` (httptest: rota do tribunal, cabeçalho, ordem das movimentações, sem chave, status de erro)
  e `agente/controladoria` (ferramenta ligada repassa o número).

## Fora de escopo
Rodada automática do Caco (`caco_rodada.go`), tela e gravação de andamentos.
