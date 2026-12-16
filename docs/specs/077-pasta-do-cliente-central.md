# 077 — Pasta do cliente como central da controladoria (sai o ClickUp)

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026); pedido do Dr. Carlos em 16/12/2026
- **Piloto:** um cliente escolhido pelo Dr. Carlos (nome fora do repositório). **Nenhum arquivo desse cliente é processado até o Dr. Carlos autorizar expressamente** (a importação só roda por ação explícita na tela, nunca sozinha).

## Objetivo

Abandonar o ClickUp: tudo que foi exportado de lá (tarefas, comentários, histórico, documentos) entra na pasta de cada cliente na
controladoria, organizado por processo, editável e permanentemente atualizado. O Pedro só complementa e corrige. O Caco consulta,
relaciona e — quando alguém envia um arquivo — **ele mesmo lança na controladoria** (palavras do Thiago: "quando eu enviar alguma coisa o próprio agente cria lá em controladoria").

## Valor e medição

Elimina o recadastro manual de cada cliente vindo do ClickUp e a digitação de cada documento novo. Medida: pastas criadas pelo
Caco/importação ÷ pastas criadas à mão; itens corrigidos pelo Pedro depois do lançamento automático.

## O que já existe (não duplicar)

- Pasta = `clientes` + `anexos_cliente` + `midias` (controladoria, specs 031/071/074).
- Tarefas, comentários, responsáveis, histórico de tarefa: módulo `tarefa` (ClickNM, 055). Importador ClickUp pela API: `importacoes`/`importacoes_mapa` (0138).
- Processos, movimentações, prazos: módulo `processo`.
- Caco: orquestrador interno, base de conhecimento (`fontes_conhecimento`), anexo no chat → `Guardar` (api/cmd/nm/agente_interno.go).

## Escopo

1. **Documento por processo:** `anexos_cliente.processo_id` opcional; origem aceita `importacao` e `agente`.
2. **Memória por cliente:** `fontes_conhecimento.cliente_id` e `processo_id` opcionais; a busca do Caco filtra por cliente quando a pergunta é sobre um cliente.
3. **Importar pacote do ClickUp por cliente:** na pasta, botão "Importar do ClickUp" recebe vários arquivos (md, json, pdf, planilhas, imagens…).
   - Markdown/JSON do ClickUp: cada `registro-clickup:<id>` vira tarefa da pasta (status, prioridade, prazo, checklist, campos, descrição) com os comentários; idempotente pelo id (`importacoes_mapa`).
   - Demais arquivos: viram `anexos_cliente` (origem `importacao`) + fonte de conhecimento ligada ao cliente; o original fica guardado intacto.
   - O que o Caco não conseguir ligar (processo ausente, CNJ no texto sem processo cadastrado, nome divergente) vira **pendência** da pasta.
   - Tarefa importada não dispara cobrança/aviso de prazo vencido (origem `clickup`).
4. **Caco lança sozinho:** arquivo anexado na conversa com o Caco → ele identifica cliente (nome/CPF/CNJ), cria a pasta se não existir, guarda o documento na pasta (e no processo, se identificado), cria tarefa/prazo quando o documento indica, e responde o que lançou com link para a pasta. Sem confirmação (autonomia `autonomo`, exceção à decisão 017 por ordem do Thiago); tudo fica no histórico e pode ser desfeito/corrigido na pasta.
   Ferramentas `x-agente` novas no domínio interno `controladoria`: `buscar_pasta`, `criar_pasta`, `guardar_documento_na_pasta`, `registrar_pendencia`. Não pode: apagar pasta, apagar documento, mudar responsável.
4b. **Caco dentro da controladoria** (Thiago, 16/12): botão com a logo do Caco na lista de pastas e em cada pasta abre o chat do Caco ali mesmo (Embedded AI Agent), com o contexto do cliente aberto; arrastar arquivos nele cria/atualiza a pasta na hora.
5. **Pendências e divergências:** tabela `pendencias_cliente` (texto, tipo: `sem_processo` | `divergencia` | `falta_documento` | `outro`, origem, resolvida_em, resolvida_por). Listadas na pasta; o Pedro resolve com um clique.
6. **Histórico de alterações da pasta:** tabela `clientes_historico` (quem — pessoa ou Caco —, o quê, antes/depois em jsonb, quando) gravada em toda escrita da controladoria; mostrada na aba Atividade.
7. **Acesso:** atendente vê e edita; resolver pendência e importar exige `admin` (padrão proposto).

## Dados (migrations novas, a partir da 0202)

- `anexos_cliente`: `processo_id uuid null` (FK composta com tenant), CHECK de origem + `importacao`, `agente`.
- `fontes_conhecimento`: `cliente_id uuid null`, `processo_id uuid null`, índice `(tenant_id, cliente_id)`.
- `pendencias_cliente` e `clientes_historico` (tenant_id, cliente_id, RLS/isolamento igual às demais da controladoria).

## Contrato (dono: agente-back)

- `POST /v1/clientes/{id}/importacao-clickup` (multipart, vários arquivos; 202 com resumo: tarefas, comentários, documentos, pendências).
- `GET /v1/clientes/{id}/pendencias`, `POST /v1/clientes/{id}/pendencias/{pid}/resolver`.
- `GET /v1/clientes/{id}/historico`.
- `GET /v1/clientes/{id}/anexos?processoId=` e `PATCH .../anexos/{aid}` (`processoId`).

## Critérios de aceitação

- Dado um pacote md do ClickUp de um cliente, quando importado na pasta, então tarefas e comentários aparecem na pasta; reimportar não duplica.
- Dado um PDF com CNJ de processo existente do cliente, quando importado, então fica no processo; CNJ sem processo vira pendência `sem_processo`.
- Dado um arquivo anexado ao Caco com o nome de um cliente, então ele aparece na pasta desse cliente (origem `agente`), o histórico registra "Caco" e o Caco responde com o link.
- Dado cliente inexistente, o Caco cria a pasta e registra pendência para conferência.
- Perguntar ao Caco "o que tem do <cliente>?" traz só fontes daquele cliente.
- Tarefa importada com prazo vencido não gera aviso.

## Falhas

- Arquivo ilegível: guardado com aviso (`sem_texto`), sem recusa.
- Homônimo (dois clientes com o mesmo nome): o Caco não escolhe; registra pendência `divergencia` e guarda no chat.
- Importação interrompida: idempotente pelo id do ClickUp e pelo hash do arquivo; repetir continua de onde parou.
- Teto de IA (023) estourado: documentos ficam guardados e a leitura pelo Caco espera.

## Fora de escopo

Importar todos os clientes de uma vez (só depois do piloto), permissão por pasta, sincronizar com o ClickUp.
