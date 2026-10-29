# 015 — A tela do NM ONE vira o front do NM 2.0, sem Supabase

- **Status:** aprovada pelo Thiago em 29/10/2026 ("aprovado, pode commitar e abrir o PR")
- **Contexto:** o Thiago (29/10/2026): "o sistema de pedro vai ser a release final, só tá faltando o zap e o agente lá pra
  rodar de verdade"; "o escritório não quer ficar refém do Supabase nem assinar o Pro, quer controle dos dados e um
  back end rápido; o sistema tá vibecodado"; "não tá em produção, o Supabase só tem dado mock"; "o front atual do NM 2
  só tinha foco nos agentes, levava pro do Pedro, que já tem tudo que o escritório precisa".
- **Não muda a 005:** as telas vêm do NM ONE, mas entram no padrão dela (TanStack Router, login por cookie, uma
  feature não importa outra). O que lá é diferente se reescreve na conversão de cada módulo (ver Consequências).

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Front | As telas do NM ONE (`github.com/pedromirandamelo91-coder/nm-one`) passam a ser o front do NM 2.0, dentro do `web/` deste repositório | Manter dois fronts; o front atual do NM 2.0 como produto |
| Backend e banco | Tudo em Go e no Postgres do NM 2.0 (decisões 003 e 006); o Supabase sai inteiro: PostgREST, RLS, edge functions, storage, auth | Supabase na nuvem (dependência e plano Pro); Supabase instalado na VPS (uns 10 containers em 2 GB, backend continua vibe-coded); traduzir as edge functions arquivo por arquivo |
| Como entra | Módulo por módulo (uma ou mais rotas): raspagem (`scripts/raspa-nm-one.py`) → spec → banco, back e front pela `entregar-feature`. A tela entra no `web/` só quando o módulo está ligado ao Go, quebrada para passar nas travas (250 linhas, lint, cara de IA) | Trazer o front inteiro de uma vez (80 arquivos acima de 250 linhas reprovam no CI); afrouxar trava |
| Dados | Nada a migrar: o Supabase do NM ONE só tem dado de teste. As 96 migrations de lá são referência do que cada módulo guarda; o schema é desenhado de novo (`rules/banco.md`) | Copiar o schema e as políticas |
| WhatsApp e agente | Saem as 13 edge functions da UAZAPI e o `ai-sales-agent`; as telas de chat e de conexão falam com a Meta oficial e os agentes que o NM 2.0 já tem | Manter a UAZAPI em paralelo |
| Ordem | Primeiro login, `/whatsapp` (WhatsAppCRM) e a conexão e o agente de `/settings` (o que faz o sistema rodar de verdade); depois os outros módulos, na ordem que o Thiago escolher pelo `docs/produto/raspagem/INDICE.md` | — |

## Consequências

- O código do NM ONE é lido, nunca copiado: entra a regra, com `arquivo:linha` na spec (`consultor-nm-one`).
- Enquanto um módulo não chega, ele continua só no repositório do NM ONE; nada dele sobe para a VPS.
- Converter um módulo inclui, além de trocar o `supabase` pelo cliente gerado: rotas do `react-router-dom` para o
  TanStack Router, `supabase.auth` para a sessão por cookie do NM 2.0 (spec 002) e o hook que importa hook de outro
  módulo passando pela API (decisão 005).
- A tela do NM 2.0 que já existe (caixa, conexões, agentes) vale como regra e contrato; a tela que fica é a do NM ONE.
- **O sistema todo migra.** Thiago (29/10/2026): "o objetivo é migrar esse sistema todo e sobrepor o que nós fizemos
  do agente lá; a diferença lá é que o sistema tá todo vibe codado". Todos os módulos do NM ONE entram, inclusive
  financeiro e recebimentos, que saem do "Fora" de `docs/produto/features.md`. Continuam fora só os que têm motivo
  legal ou de API, não de escopo: campanha em massa e prospecção ativa (OAB e Meta) e WhatsApp não oficial (UAZAPI,
  QR code e a telefonia do `get-wavoip-token`). Parte de módulo que caia nesses três vira pergunta ao Thiago na spec.
- **A DEFINIR com o Pedro:** a partir de quando o repositório do NM ONE congela e as mudanças dele passam a vir por PR aqui.
  Enquanto não congelar, cada commit dele num módulo já convertido vira retrabalho.
