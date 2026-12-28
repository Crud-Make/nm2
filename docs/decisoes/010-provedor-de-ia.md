# 010 — Provedor de IA dos agentes

- **Status:** provedor e modelos substituídos pela [038](038-openai-no-lugar-da-anthropic.md); o resto vale. Aprovada pelo Thiago em 25/10/2026 ("Anthropic (Claude)", na pergunta da spec 018; "SIM" à spec)
- **Contexto:** a spec 018 cria o primeiro agente que chama modelo (papéis Atendimento e Operador). Provedor de IA é
  peça nova (AGENTS.md, princípio 7). O nm-connect tinha 5 provedores com chave por organização
  (`edge/llm/run-model-call.ts:701`, `providers.ts:1-60`) e o Vercel AI Gateway, que o NM 2.0 descarta.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Provedor | Anthropic (Claude), um só, com a chave da plataforma em env (`ANTHROPIC_API_KEY`); a IA vem incluída na assinatura do escritório (Thiago, 25/10: "incluida na assinatura, bota no env"); o MinutoNM usa chave própria, `MINUTAS_ANTHROPIC_API_KEY` (spec 019, item 19) | Vários provedores e chave por escritório (BYOK): tela, cifra e teste de credencial sem cliente pedindo |
| Modelos | `claude-sonnet-5-5` conversa (papel Atendimento); `claude-haiku-5-5` no fechamento (Operador), na compactação e no veto de promessa | Modelo escolhido na tela: o escritório ajusta instruções, não infraestrutura (spec 018, "papéis prontos") |
| Onde mora | Um pacote só em `api/internal/plataforma/` chama o provedor; os módulos dependem de uma interface pequena dele | Chamada ao provedor espalhada pelos módulos |
| Biblioteca | O `agente-back` escolhe entre o SDK oficial e `net/http`, com o `consultor-go`, e justifica no PR (`rules/seguranca.md`) | — |
| Custo | Tokens e custo em centavos gravados em cada turno (`turnos_agente`, spec 018) | Custo desconhecido virando zero (bug do nm-connect, `cost_cents` nulo) |
| Dados | Dados do WhatsApp não podem treinar modelo (termos da Meta, https://www.whatsapp.com/legal/business-solution-terms/); conferir nos termos comerciais da Anthropic antes de ligar o 1º escritório | — |

## Consequências

- Trocar de provedor é trocar o pacote de `plataforma/`, não os módulos.
- Sem a chave no env, o agente não liga: aviso na Central (spec 013), nunca silêncio (spec 018, cenário 12).
- A chave nunca vai para log, commit ou chat (`rules/seguranca.md`).
- Imagem (spec 048, assinatura): o pacote `plataforma/ia` manda a foto em base64 no mesmo `net/http`, sem dependência nova; só JPEG, PNG, GIF e WebP até 10 MB em base64 (https://platform.claude.com/docs/en/build-with-claude/vision). Fora disso (HEIC) não se envia nem se converte: a análise fica `nao_analisada`.
