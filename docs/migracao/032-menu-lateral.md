# 032 — Menu lateral do NM ONE (Jurídico e Empresarial)

**Estado:** a fazer. **Branch:** `feat/nmone-menu-lateral`. Siga o `docs/migracao/README.md` inteiro.

Você vai trocar o menu lateral do NM 2.0 pelo do NM ONE. Um PR só.

## Leia, além do README

1. `docs/specs/032-nm-one-menu-lateral.md` — aprovada. Cenários **1 a 8** e as decisões do Thiago.
2. `docs/specs/014-menu-lateral-por-grupo.md` (menu atual) e `docs/specs/025-central-de-chaves.md` (Chaves só para o dono).

## O que o NM 2.0 já tem

Em `web/src/app/`: `menu-lateral.tsx`, `grupo-do-menu.tsx`, `menu-do-perfil.tsx`, `catalogo-do-menu.ts` (com
`tela: false` para esconder o que não existe e `soDono`), `use-menu.ts`, `use-grupos-fechados.ts`, `use-saida.ts` e os
testes de cada um. Reaproveite a lógica (dono, tela pronta, sair); troque o visual e a organização.

## A tela original (só ler)

`~/Documents/pedro/nm-one/src/components/layout/`:
- `AppSidebar.tsx` (403 linhas): itens e blocos (linhas 93-119), rodapé com conta, tema e Configurações. Entra quebrado.
- `SeletorDeArea.tsx`: o seletor Jurídico / Empresarial, aberto e recolhido.
- `src/hooks/useAreaAtiva.ts`: a escolha guardada no `localStorage`, com `try/catch`.

**Fora:** `GlobalSearchBar.tsx`, `AdicionarMenu.tsx`, `NotificationBell.tsx`, contador do Chat, `useOrganizacao`
(o NM 2.0 não tem `areas` no banco: todo escritório tem os dois ambientes).

## O que fazer

- Catálogo: cada item ganha `ambiente` (`juridico`, `empresarial`, `ambos`) e `bloco`. Itens do NM ONE sem tela no NM 2.0
  entram com `tela: false` (Meu Painel, Agenda, Chat, Controladoria, Audiências, Produção Jurídica, Cálculos, Funil,
  Marketing, Financeiro, BI, Equipe), para aparecerem sozinhos quando cada módulo for mesclado.
- Onde fica o que só o NM 2.0 tem (decisão do Thiago, 30/10):
  - Caixa de entrada → "Começo do dia", nos dois ambientes;
  - Processos → Jurídico, "Casos"; MinutoNM → Jurídico, "Trabalho técnico";
  - Agente, Conhecimento, Conexões e Templates → **bloco próprio "Agentes de IA"**, visível nos dois ambientes, depois
    dos blocos do ambiente (Thiago, 30/10);
  - Chaves (só dono) → menu de **Configurações** no rodapé.
- Ambiente padrão na primeira visita: **Jurídico**. Com o armazenamento bloqueado, abre no padrão sem erro (cenário 3).
- Abrir uma tela pelo endereço marca o item e troca o ambiente se ele for do outro (cenário 6).
- Os ícones do NM ONE vêm do `lucide-react`. Se o NM 2.0 não tiver essa dependência, **pare e pergunte** antes de
  instalar (dependência nova exige justificativa, `rules/seguranca.md`); desenhar os ícones em `web/src/app/icones.tsx`
  é a alternativa.

## Limites desta tarefa

- Só em `web/src/app/` (menu, layout, ícones) e no `router.tsx` se preciso. Nada nas features.
- Até cerca de 400 linhas alteradas. Se não couber, entregue catálogo, seletor e blocos neste PR e o rodapé no próximo.

## Pare e pergunte se

- algum item do NM 2.0 não tiver lugar claro pelas decisões acima;
- o tema claro/escuro do NM ONE não bater com o `use-tema.ts` do NM 2.0;
- for preciso instalar dependência.
