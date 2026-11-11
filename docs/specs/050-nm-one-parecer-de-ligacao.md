# 050 — Migração do NM ONE: Parecer de ligação (upload do áudio)

- **Status:** migração do NM ONE — aprovada pelo Thiago em 03/11/2026 ("aprovada as specs")
- **Base:** decisão 015 (NM ONE vira o front), decisão 008 (mídia: disco + `midias` + River), decisão 010 (provedor de
  IA), decisão 003 (dados), decisão 007 (integração agêntica); specs 023 (teto de gasto da IA), 031 (pasta do cliente),
  045 (tarefas).

Todo `arquivo:linha` sem pasta é do clone do NM ONE (só leitura). Regra, não código: nada do NM ONE é copiado.

## O que fica de fora

Decisão do Thiago (03/11): o áudio vem por **upload do arquivo depois da ligação** (a pessoa liga pelo celular). Por
isso o NM ONE tinha e **não** entra:

- WaVoIP (ligação pelo navegador), QR code de pareamento, discagem, gravação ao vivo.
- Soniox (transcrição em tempo real) e o coach de vendas durante a ligação.
- A estimativa de duração pelo tamanho do arquivo (`supabase/functions/ia-parecer-ligacao/index.ts:129`, "estimativa
  grosseira"): aqui a duração é lida do arquivo (`ffprobe`, já na imagem pela decisão 008).
- A chave da OpenAI do próprio escritório (`index.ts:259`): o provedor é da plataforma (decisão 010).
- **Evolução futura, fora desta spec:** Calling API da WhatsApp Cloud API (ligação pelo número oficial, gravação sem
  upload). Vira spec própria com o `consultor-meta`.

## Definição do dono

- **Quem usa:** a equipe que liga para cliente pelo celular.
- **Por quê:** o que o escritório prometeu na ligação é o que o cliente cobra depois (`index.ts:39-41`).
- **A ideia:** depois da ligação a pessoa sobe o áudio no contato; a fila transcreve e escreve o parecer; fica no
  histórico de ligações do contato.
- **O que a pessoa vê:** o histórico de ligações do NM ONE (`src/components/calls/HistoricoDeLigacoes.tsx`), com o
  botão "Enviar áudio da ligação" e "Gerar de novo".

## Problema

Hoje a ligação feita no celular não deixa rastro no sistema: a promessa feita ao cliente fica na cabeça de quem ligou.

## Comportamento esperado

1. **Dado** um contato do meu tenant, **quando** envio um áudio (mp3, m4a, ogg, opus, wav, webm) de até 25 MB
   (`index.ts:261`), **então** recebo `202` com a ligação em `ouvindo` e um job no River.
2. **Dado** um arquivo acima de 25 MB, **quando** envio, **então** `413` com "O áudio é grande demais (limite de 25 MB)."
3. **Dado** um áudio com menos de 10 s (padrão proposto), **quando** o job lê a duração, **então** a ligação fica
   `nao_gravada` com o motivo "áudio curto demais" e nenhuma chamada à IA.
4. **Dado** o job, **quando** transcreve e gera o parecer, **então** grava `transcricao`, o `parecer` no formato do NM
   ONE (`index.ts:56-71`: `resumo`, `assunto`, `o_que_o_cliente_queria`, `o_que_foi_prometido[{o_que, quando}]`,
   `documentos_pendentes`, `prazos_ou_datas_citados`, `valores_citados`, `estado_do_cliente`, `precisa_de_atencao`,
   `proximo_passo_sugerido`, `limitacao`) e o estado `pronto`. `quem_ligou` sai: o upload é sempre do escritório.
5. **Prompt:** as regras de `index.ts:33-53` valem para todo nicho: nunca inventar (null ou lista vazia), áudio ruim
   vai em `limitacao` sem deduzir o resto, não opinar sobre mérito, `o_que_foi_prometido` é o campo principal. O
   contexto do público ("advocacia previdenciária do interior da Bahia", `index.ts:33-38`) vira texto do nicho em
   `nicho/<nome>/` (advocacia é o primeiro); o núcleo do prompt fica igual.
6. **Dado** a resposta da IA fora do JSON esperado, **quando** o job valida, **então** a ligação fica `falhou`
   ("não ficou pronto") com a transcrição guardada, se houver.
7. **Dado** cada chamada ao modelo (transcrição e parecer, inclusive a que falhou), **então** o custo soma no gasto do
   escritório (spec 023, `agente.SomarGastoIA`, `back/internal/agente/gasto_ia.go:18`).
8. **Dado** o teto de gasto atingido (spec 023), **quando** o job vai chamar a IA, **então** não chama e a ligação fica
   `falhou` com o motivo "teto de gasto da IA do mês atingido"; o áudio fica guardado.
9. **Dado** uma ligação `falhou` ou `pronto`, **quando** clico "Gerar de novo" (falta no NM ONE), **então** volta a
   `ouvindo` e um job novo roda; duas cliques seguidas geram um job só (único por ligação enquanto `ouvindo`).
10. **Dado** o histórico do contato, **quando** abro, **então** vejo as ligações da mais nova para a mais velha
    (`src/hooks/useLigacoesDoContato.ts:37-38`) com estado: **Ouvindo…**, **Não gravada** (motivo), **Não ficou pronto**
    (motivo + "Gerar de novo") ou o parecer aberto; sem parecer, "Esta ligação não tem parecer. A gravação continua
    guardada." (`HistoricoDeLigacoes.tsx:89`).
11. **Dado** um usuário de outro tenant, **quando** pede a ligação, o áudio ou o reprocessar, **então** `404`.
    O NM ONE não checava dono na edge function (`index.ts`, nenhuma verificação de usuário).
12. **Dado** um atendente, **quando** sobe áudio em qualquer contato do tenant, **então** pode (igual ao NM ONE);
    apagar ligação só o admin ou quem subiu.
13. **Dado** o áudio, **quando** alguém do tenant clica ouvir, **então** a API serve o arquivo pela sessão
    (decisão 008, `nosniff`).

## Cenários de falha

- **Primeira execução:** contato sem ligação → "Nenhuma ligação registrada" e o botão de enviar.
- **Provedor fora ou timeout:** River tenta 3 vezes com espera; depois `falhou` com "o serviço de transcrição não
  respondeu"; "Gerar de novo" disponível.
- **Credencial inválida (401 do provedor):** `falhou` sem nova tentativa; log sem dado pessoal; aviso à plataforma
  (spec 013), não ao escritório.
- **Repetição:** mesmo `Idempotency-Key` no upload não cria segunda ligação.
- **Arquivo inválido:** tipo fora da lista ou `ffprobe` falha → `422` no upload.
- **Falha parcial:** transcrição ok, parecer falha → guarda a transcrição; reprocessar refaz só o parecer.

## Decisões técnicas

- **Armazenamento:** já decidido — decisão 008: disco (`MIDIA_DIR/<tenant>/<midia_id>`) com metadados em `midias`.
  Sem decisão nova.
- **Provedor de transcrição: A DEFINIR.** O NM 2.0 não tem decisão (spec 005:80 e 018:157 deixam a transcrição para a
  "fase 2"; a decisão 010 cobre o modelo de texto). **Proposta padrão:** OpenAI `whisper-1`, o mesmo do NM ONE
  (`index.ts:29`), atrás de uma interface `Transcrever(ctx, arquivo) (texto, segundos, erro)`, chave pela central de
  chaves (spec 025); registrar como decisão 0xx no PR do back. O parecer usa o provedor da decisão 010.

## Dados

Migration `0111_cria_ligacoes.sql` (módulo `ligacao`, novo): `ligacoes` (`id uuid`, `tenant_id`, `contato_id` FK,
`midia_id` FK `midias`, `enviado_por` FK `usuarios`, `duracao_segundos int`, `estado text CHECK IN
('ouvindo','nao_gravada','pronto','falhou')`, `motivo text`, `transcricao text`, `parecer jsonb`, `modelo text`,
`tentativas int DEFAULT 0`, `criado_em`, `atualizado_em`). Índice `(tenant_id, contato_id, criado_em DESC)`.
Corrida do reprocessar: `UPDATE ... SET estado='ouvindo' WHERE id=$1 AND tenant_id=$2 AND estado <> 'ouvindo'
RETURNING` — só quem virou enfileira (decisão 003). Job River com `UniqueOpts` por `ligacao_id`.

## Contrato

| Rota | `x-papel` | `x-agente` | `x-limites` / `x-externos` |
|---|---|---|---|
| `POST /v1/contatos/{id}/ligacoes` (multipart, `Idempotency-Key`) | atendente | não | 25 MB; provedor de transcrição e IA (pelo job) |
| `GET /v1/contatos/{id}/ligacoes` | atendente | sim (leitura) | — |
| `GET /v1/ligacoes/{id}` | atendente | sim (leitura) | — |
| `GET /v1/ligacoes/{id}/audio` | atendente | não | — |
| `POST /v1/ligacoes/{id}/reprocessar` | atendente | não | IA (pelo job) |
| `DELETE /v1/ligacoes/{id}` | atendente (admin ou quem subiu) | não | — |

## Front

`web/src/features/ligacoes/`: `HistoricoDeLigacoes`, `EnviarAudioDialog`, `ParecerDaLigacao`, hook
`useLigacoesDoContato` com `refetchInterval` enquanto houver `ouvindo`. Na pasta do cliente (spec 031) e no contato.
Mesma disposição do NM ONE; sem selo "IA"; até 250 linhas por arquivo.

## Agente integrado

- **Tipo:** AI-Powered Feature.
- **O que faz:** transcreve e escreve o parecer; o agente interno lê o parecer (`GET /v1/ligacoes/{id}`) e pode
  **sugerir** uma tarefa a partir de `o_que_foi_prometido` (sugestão que a pessoa aceita na tela, spec 045).
- **Não pode:** criar prazo, criar tarefa sozinho, mandar mensagem ao cliente prometendo algo, opinar sobre mérito
  (`index.ts:23-26`: "A IA PROPÕE. Nada aqui vira tarefa, prazo ou compromisso sozinho").
- **Teste:** áudio de fixture com uma promessa → parecer com a promessa em `o_que_foi_prometido` e nenhuma tarefa
  criada; áudio sem promessa → lista vazia; provedor falso na fronteira.

## Riscos e impactos

- Dado sensível (voz, saúde, benefício): áudio só pela sessão do tenant; log sem nome, telefone ou transcrição.
- Custo da IA: cada minuto soma no teto (spec 023); mínimo de 10 s evita chamada inútil.
- Parecer errado lido como verdade: `limitacao` visível e a regra de nunca inventar; nada vira tarefa sozinho.
- Disco: áudio de 25 MB por ligação entra no volume de mídia e no backup (decisão 008).
- Volta atrás: rota e tabela novas; desligar é esconder o botão.

## Valor e medição

- **Trabalho manual eliminado:** escrever o resumo da ligação e lembrar do que foi prometido.
- **Hipótese:** com o parecer no contato, promessa feita na ligação vira tarefa mais vezes e o cliente cobra menos.
- **Métrica principal:** % de ligações com promessa cuja sugestão de tarefa foi aceita.
- **Proteção:** % `falhou`; custo médio por ligação; tempo de `ouvindo` a `pronto` (p95 < 2 min).
- **Eventos:** `ligacao.enviada.v1`, `ligacao.pronta.v1`, `ligacao.falhou.v1` (motivo), `ligacao.reprocessada.v1`.
  Sem dado pessoal.
- **Linha de base:** primeira medição. **Comparar em:** 14 dias de uso.
