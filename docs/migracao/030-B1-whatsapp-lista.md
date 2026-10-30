# 030-B1 — /whatsapp: lista de conversas e conversa aberta

**Estado:** a fazer. **Branch:** `feat/nmone-whatsapp-lista`. Siga o `docs/migracao/README.md` inteiro.

Você vai migrar a **parte B1 da spec 030: a lista de conversas e a conversa aberta do `/whatsapp` do NM ONE**. Só isso neste PR. Envio, mídia, tempo real e janela de 24 h ficam para o B2.

## Leia, além do README
1. `docs/produto/raspagem/REGRAS-GROK.md` — as regras deste trabalho. Valem sempre.
2. `docs/specs/030-nm-one-primeiro-modulo.md` — parte B. Este PR cobre os cenários **7, 8, 13 e 14**.
3. Decisões 005, 001, 003 e 004 em `docs/decisoes/`, e `AGENTS.md`.
4. `docs/produto/raspagem/INDICE.md`, linha `/whatsapp`.
5. `contrato/openapi.yaml`: `GET /v1/conversas`, `GET /v1/conversas/{id}`, `GET /v1/conversas/{id}/mensagens`, `POST /v1/conversas/{id}/lida`, `GET /v1/etiquetas`.

## O ponto mais importante: a lógica já existe no NM 2.0
`web/src/features/caixa-de-entrada/` já tem a API (`api/conversas.ts`, `api/mensagens.ts`, `api/etiquetas.ts`), as regras (`regras/`), os mocks (`mocks/`) e os testes. **Reaproveite tudo isso.** O trabalho é trocar a **aparência** dos componentes de `caixa-de-entrada/componentes/lista` e `componentes/conversa` pela do NM ONE. Não crie uma feature nova, não duplique hooks e não reescreva regra que já tem teste.

## A tela original (só ler, não editar)
`~/Documents/pedro/nm-one/src/components/whatsapp/`:
- `WhatsAppCRM.tsx` (490 linhas): o layout da página.
- `ListaConversas.tsx` e `ItemConversa.tsx`: a lista.
- `LeadSmartHeader.tsx`: o cabeçalho da conversa aberta.

**Fora deste PR** (não traga): `WhatsAppSetup.tsx`, `WhatsAppReconnectModal.tsx` e `WhatsAppStatusBadge.tsx` (são da uazapi, que sai), `MeetingTranscriptionModal.tsx` (outro módulo), `MediaMessage.tsx` e a caixa de envio (B2).

## O que fazer
- A lista e a conversa ficam **iguais ao NM ONE**: layout, cores, textos, ícones, ordem dos elementos.
- A lista mostra as conversas da mais recente para a mais antiga (cenário 7).
- Abrir uma conversa mostra as mensagens e marca a conversa como lida (cenário 8).
- Escritório sem número conectado mostra o estado vazio do NM ONE, com o caminho para a conexão (cenário 13). Se o NM ONE não tiver esse estado, pare e pergunte.
- Os 4 estados (carregando, vazio, erro, com dados), nos dois painéis (cenário 14).
- Funcionalidades que o NM 2.0 já tem e o NM ONE não mostra (assumir, passar, resumo, CPF, processos, retorno etc.) **continuam funcionando**. Se não houver lugar para elas no visual do NM ONE, pare e pergunte. Não apague nada.
- Arquivo acima de 250 linhas do NM ONE (`WhatsAppCRM.tsx`, `ItemConversa.tsx`) entra quebrado em arquivos menores, sem mudar o visual.

## Limites desta tarefa
- Até cerca de 400 linhas alteradas. Se não couber, entregue a lista neste PR e a conversa aberta no próximo, e diga isso no PR.
- Só dentro de `web/src/features/caixa-de-entrada/` (e da rota que monta a página, se preciso). Nada em `contrato/`, `.claude/`, travas do CI ou no repositório do Pedro. Sem merge, sem push na `main`.

## Pare e pergunte se
- Faltar no contrato um endpoint que a tela precise. Não invente rota.
- Uma funcionalidade atual do NM 2.0 não tiver lugar no visual do NM ONE.
- Não der para manter a tela igual sem mexer fora da feature.
- A spec não disser o que fazer em algum estado.
