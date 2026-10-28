# 014 — Menu lateral por grupo

- **Status:** aprovada pelo Thiago em 25/10/2026 ("aprovado a 014")

## Definição do dono

- **Pedido (Thiago, 24/10/2026):** "ponha a flag la em cima e separe atendimeto crm e agentes de ia que nem tem na
  lateral faca melhor"; depois de ver os grupos do nm-connect: "ok".
- **Quem usa:** atendente e dono.
- **O que a pessoa vê:** o menu lateral em grupos com título em cima de cada um, como o do nm-connect
  (`lib/navigation/catalogo.ts:89-100`, `components/shell/Sidebar.tsx`).

## Comportamento esperado

1. O menu mostra os grupos nesta ordem, cada um com o título em cima: **Atendimento** (Caixa de entrada, Agenda),
   **CRM**, **Agentes de IA**, **Canais** (Conexões, Templates).
2. Grupo sem nenhuma tela pronta não aparece (hoje CRM e Agentes de IA); entra sozinho quando a primeira tela dele
   existir. Nenhum item sem função (`rules/qualidade.md`).
3. Clicar no título fecha e abre o grupo; o navegador lembra quais ficaram fechados (nm-connect `Sidebar.tsx:59-80`).
   Sem armazenamento disponível, tudo aberto.
4. Menu recolhido (trilho de 64 px): os títulos somem, os grupos ficam separados por uma linha e sempre abertos
   (nm-connect `Sidebar.tsx:293-295`); o nome do item aparece ao passar o mouse.
5. O item da tela atual fica marcado, como hoje (`web/src/app/menu-lateral.tsx`).
6. Celular: a gaveta mostra os mesmos grupos.
7. Thiago (28/10/2026): "quando clicar no nm voltar pro menu inicial" — o "NM" do cabeçalho é link para `/` (a Caixa,
   aba fila).
8. Thiago (28/10/2026): "adicione a opção de sair lá no final" — "Sair" é o último item do menu lateral (recolhido, só o
   ícone com o nome ao passar o mouse); encerra a sessão e leva ao login, como o "Sair" do menu do perfil, que continua.

## Fora do escopo

Telas novas de CRM e de Agentes de IA; "Ver tudo em…" (hub); Análise e Organização.

## Dados e API

Nenhum.

## Valor e medição

- **Hipótese:** com as telas separadas por assunto, o atendente acha a tela certa sem procurar.
- **Métrica principal:** não se aplica a medir agora (menu com 4 telas); rever quando CRM e IA tiverem telas.
- **Eventos:** nenhum.
