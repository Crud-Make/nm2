# 032 — Migração do NM ONE: menu lateral com Jurídico e Empresarial

- **Status:** aprovada pelo Thiago em 30/10/2026 (aceitas as propostas padrão dos A DEFINIR).
- **Base:** decisão 015 (NM ONE vira o front), decisão 005 (front), spec 014 (menu atual do NM 2.0), spec 030 (login).
- **Tela original:** `~/Documents/pedro/nm-one/src/components/layout/AppSidebar.tsx` (403 linhas),
  `SeletorDeArea.tsx`, `src/hooks/useAreaAtiva.ts`, `AppLayout.tsx`.

## Definição do dono

- **Quem usa:** o escritório (Pedro e a equipe).
- **Por quê:** "o objetivo é migrar esse sistema todo"; "o sistema tem que ficar igualzinho, lembre de só mexer nos
  fundos" (Thiago, 29/10, decisão 015). Em 30/10: "vamos foca nas feature que tem la tipo o menu lateral tem a parte
  juridica e a comecial".
- **A ideia:** o menu do NM 2.0 passa a ser o do NM ONE: o seletor Jurídico / Empresarial no topo e os setores em
  blocos. Cada módulo do NM ONE aparece no menu quando ganhar a tela no NM 2.0.
- **O que a pessoa vê:** o menu do NM ONE, igual.

## Problema

O menu do NM 2.0 é organizado por grupos técnicos (Atendimento, CRM, Jurídico, Agentes de IA, Canais, Plataforma).
O escritório já usa o do NM ONE, separado por ambiente e por momento do dia. Sem o menu, cada módulo migrado entra num
lugar diferente do que a equipe conhece.

## Como é no NM ONE

- **Seletor de ambiente** no topo: Jurídico ou Empresarial (`SeletorDeArea.tsx`). Só aparece para quem tem as duas
  áreas. A escolha fica no navegador (`localStorage`, chave `nm-one:area-ativa`): é conforto, não permissão
  (`useAreaAtiva.ts`).
- **Itens por ambiente e bloco** (`AppSidebar.tsx:93-119`):

| Ambiente | Bloco | Itens |
|---|---|---|
| os dois | Começo do dia | Meu Painel, Agenda |
| Empresarial | Começo do dia | Chat |
| Jurídico | Casos | Controladoria, Processos, Audiências |
| Jurídico | Trabalho técnico | Produção Jurídica, Cálculos |
| Empresarial | Comercial | Funil de Vendas, Marketing e Vendas |
| Empresarial | Gestão | Financeiro, Business Intelligence, Equipe |

- **Rodapé:** conta (Meus dados, Sair da conta), botão de tema claro/escuro e Configurações (`/settings`, Integrações).
- **Recolhido:** os nomes dos blocos somem e o seletor vira um botão só.
- Regra do NM ONE: "não adicionar itens soltos; nova funcionalidade entra dentro de um destes módulos"
  (`AppSidebar.tsx:55-58`).

## Comportamento esperado

1. **Dado** a pessoa logada, **quando** abre qualquer tela, **então** vê o menu com o visual do NM ONE: logo, seletor,
   blocos com título, rodapé com conta, tema e configurações.
2. **Quando** troca de Jurídico para Empresarial, **então** o menu mostra só os itens do ambiente escolhido e os de
   "os dois", e a escolha continua na próxima visita no mesmo navegador.
3. **Dado** o navegador com armazenamento bloqueado, **quando** abre o sistema, **então** o menu abre no ambiente
   padrão, sem erro.
4. **Dado** um módulo do NM ONE que ainda não tem tela no NM 2.0, **então** o item dele **não aparece** (nenhum botão
   sem função, `rules/qualidade.md`). Ele aparece quando o módulo for mesclado, mudando só o catálogo do menu.
5. **Quando** recolhe o menu, **então** os títulos dos blocos somem e o seletor vira um botão, como no NM ONE.
6. **Dado** uma tela aberta pelo endereço, **então** o item dela fica marcado no menu, e o ambiente troca sozinho se o
   item for do outro ambiente.
7. Itens de dono da plataforma (Chaves, spec 025) continuam visíveis só para o dono.
8. Sair da conta usa o `DELETE /v1/sessao` da spec 030 (já pronto).

## Decisões do Thiago (30/10/2026)

Aprovadas as propostas abaixo.

1. **Ambientes do escritório.** No NM ONE, a organização tem `areas` no banco. O NM 2.0 não tem. Proposta: **todo
   escritório tem os dois ambientes** e vê o seletor; nada muda no banco agora. Se um dia houver cliente só empresarial,
   vira spec.
2. **Ambiente padrão** na primeira visita. Proposta: **Jurídico**.
3. **Onde ficam os itens que só o NM 2.0 tem:**
   - Caixa de entrada → bloco "Começo do dia", nos dois ambientes (no NM ONE o `/whatsapp` não está no menu).
   - MinutoNM → Jurídico, "Trabalho técnico" (é a produção de peças).
   - Processos → Jurídico, "Casos" (já existe).
   - Agente, Conhecimento, Conexões e Templates → **bloco próprio "Agentes de IA"** no menu, nos dois ambientes,
     depois dos blocos do ambiente (Thiago, 30/10: "bloco próprio no menu").
   - Chaves → Configurações, só para o dono.
   Aprovado assim.
4. **Meu Painel e Agenda** ainda não têm tela no NM 2.0: ficam escondidos até os módulos deles. Proposta: assim.

## Fora do escopo

- As telas dos módulos (cada uma tem a própria spec: Controladoria é a 031).
- Busca global, sino de avisos e o botão "Adicionar" do topo do NM ONE (`GlobalSearchBar.tsx`, `AdicionarMenu.tsx`):
  ficam para uma spec do cabeçalho.
- Contador de não lidas do Chat (o Chat ainda não existe no NM 2.0).
- Permissão por ambiente no banco (ver A DEFINIR 1).

## Dados

Nenhuma tabela. A escolha do ambiente fica no navegador.

## API

Nenhuma rota nova. Usa `GET /v1/eu` (dono da plataforma) e `DELETE /v1/sessao`.

## Front

- Substitui `web/src/app/menu-lateral.tsx`, `grupo-do-menu.tsx`, `menu-do-perfil.tsx` e `catalogo-do-menu.ts` pelo
  visual do NM ONE. O catálogo passa a ter `ambiente` (`juridico`, `empresarial`, `ambos`) e `bloco` por item, e
  continua com `tela: false` para esconder o que não existe.
- O seletor e a escolha do ambiente ficam em `web/src/app/` (é o layout, não uma feature).
- `AppSidebar.tsx` tem 403 linhas: entra quebrado (seletor, bloco, rodapé, conta), sem mudar o visual.
- Teste: um por cenário (Vitest + Testing Library), incluindo o armazenamento bloqueado.

## Riscos

- Quem já usa o NM 2.0 acha os itens de configuração em outro lugar (rodapé). Mitigação: o PR lista onde cada item foi.
- Reverter: reverte o PR; nada no banco.

## Valor e medição

- **Hipótese:** com o menu que a equipe já conhece, cada módulo migrado é achado sem treinamento.
- **Métrica principal:** captura lado a lado com o NM ONE, aberto e recolhido, nos dois ambientes.
- **Métrica de proteção:** nenhum item do menu leva a tela vazia ou inexistente.
- **Eventos:** não se aplica.

## Critérios de aceitação

- Cada cenário de 1 a 8 vira teste.
- `pnpm -C web fronteira`, `scripts/trava-front.py`, lint, tipos e build passam.
- Teste de verdade (skill `revisar-grok`, passo 7b): navegador contra a API real, troca de ambiente, recolher, sair.
