# 040 — Migração do NM ONE: Equipe (`/equipe`)

- **Status:** rascunho
- **Base:** decisão 015 (NM ONE vira o front), decisão 005 (front), specs 002 (login, sessão, convite, papéis),
  021 (consulta à equipe), 032 (menu: Empresarial, bloco Gestão).

Raspagem: `docs/produto/raspagem/equipe.md` (NM ONE `5fc32e5`, 29/10/2026). Todo `arquivo:linha` sem pasta é do
clone do NM ONE. Regra, não código: nada do NM ONE é copiado.

## Definição do dono

Só o que já está registrado na spec 030, na 032 e na decisão 015.

- **Quem usa:** o escritório (Pedro e a equipe, que usam o NM ONE hoje) (spec 030).
- **Por quê:** "o objetivo é migrar esse sistema todo" (Thiago, 29/10, decisão 015).
- **A ideia:** a tela do NM ONE, igual, falando com o NM 2.0 em vez do Supabase (spec 030).
- **O que a pessoa vê:** "o sistema tem que ficar igualzinho, lembre de só mexer nos fundos" (Thiago, 29/10, spec 032).
  No menu: Empresarial, bloco Gestão, item Equipe (spec 032).

## O módulo em 4 linhas

1. `/equipe` é a grade de colaboradores: foto, nome, cargo (Administrador, Gestor, Colaborador) e quantas tarefas a pessoa já concluiu.
2. Busca por nome; carregando, vazio ("Nenhum colaborador encontrado") e com dados (`src/pages/EquipePage.tsx`).
3. Só o administrador vê "Adicionar colaborador": nome, e-mail e cargo (`src/components/equipe/NovoColaboradorModal.tsx`).
4. No NM ONE a conta nasce na hora com senha temporária mostrada na tela; no NM 2.0 o acesso nasce por convite (spec 002).

## Tamanho (raspagem)

- **Front:** 8 arquivos, 944 linhas, nenhum acima de 250. Do módulo: `EquipePage` (89) e `NovoColaboradorModal`
  (122); o resto é casca comum ou de outro módulo (`useTarefas`, `useAuth`, `useUserRole`, `gravatar`).
- **Tabelas:** 3 (`profiles`, e `tarefas` e `tarefa_observacoes`, do Meu Painel, só para contar concluídas).
- **RPC, edge function, storage, tempo real:** nenhum. **Pagamento externo:** nenhum.

## O que o NM 2.0 já cobre (referência, não se refaz)

| NM ONE | NM 2.0 | Falta |
|---|---|---|
| `profiles` (nome, cargo, foto) | `usuarios` (`api/migrations/0030_cria_usuarios_e_sessoes.sql`: nome, e-mail, papel, ativo) | papel `gestor` (A DEFINIR 1); foto (A DEFINIR 3) |
| `useTeamProfiles` lê todos, qualquer pessoa logada (`src/hooks/useUserRole.ts:54-66`) | `GET /v1/usuarios`, só admin (spec 002, API) | rota de leitura para qualquer da equipe, sem e-mail |
| `useCriarColaborador`: `signUp` no navegador + senha temporária (`useUserRole.ts:68-120`) | `POST /v1/convites` (admin, link de 72 h, só o hash guardado) e `POST /v1/convites/aceitar` (spec 002, cenários 16-18) | a tela mostrar o link no lugar da senha (A DEFINIR 2) |
| papel `admin` decide botões (`useUserRole.ts:21-44`) | `x-papel` no servidor, `403` (spec 002, cenário 20) | nada |
| — | `POST /v1/usuarios/{id}/desativar` (spec 002) | sem botão no NM ONE (A DEFINIR 4) |
| — | consulta à equipe pelo agente (spec 021) | nada: não aparece nesta tela |
| contagem de tarefas concluídas (`EquipePage.tsx:25-31`) | o NM 2.0 não tem tarefas (spec 026, Fora do escopo) | depende do módulo Meu Painel (A DEFINIR 5) |

## Problema

No NM ONE, criar colaborador é um `signUp` feito **no navegador do admin**, e o cargo é gravado pela própria conta
nova logo depois (`useUserRole.ts:92-114`): o comentário diz que "o próprio dono da conta pode alterar o próprio
perfil" (`:84-91`). Se a política de `profiles` deixa a pessoa alterar a própria linha, **qualquer conta pode se dar
o cargo `admin`**. A senha temporária usa `Math.random` (`:68-71`) e aparece na tela para ser passada adiante. A
lista da equipe é lida por qualquer autenticado de qualquer escritório (política de `profiles` em
`20260114203424_*.sql`). No NM 2.0 isso já está resolvido pela spec 002; falta a tela.

## Divisão em partes

Módulo pequeno: duas partes de ~400 linhas ou menos.

| Parte | O que entra | Depende de |
|---|---|---|
| **040-A** | API: `GET /v1/equipe`; papel `gestor` (se aprovado); contagem de concluídas como campo opcional | spec 002 |
| **040-B** | Tela `/equipe` e "Adicionar colaborador" pelo convite | 040-A |

## Comportamento esperado

### 040-A. Leitura da equipe

1. **Listar.** **Dado** uma pessoa logada, **quando** abre `/equipe`, **então** vê os usuários **ativos** do próprio
   escritório, por nome, com id, nome e papel; nunca e-mail, senha ou dado de sessão.
2. **Rótulos:** `admin` → "Administrador", `gestor` → "Gestor", `atendente` → "Colaborador" (`EquipePage.tsx:13-17`).
3. **Busca** por nome, sem diferenciar maiúscula (`EquipePage.tsx:33-36`); na tela, como lá (a lista é pequena).
4. **Tarefas concluídas:** campo `tarefasConcluidas` nulo enquanto o módulo de tarefas não existir; a tela mostra
   "—" no lugar do número (A DEFINIR 5).
5. **Tenant:** tenant A não vê usuário de B (teste).

### 040-B. Tela e convite

6. **Botão "Adicionar colaborador"** só para admin (`EquipePage.tsx:48-52`); a trava é o `x-papel` do servidor.
7. **Validação** (`NovoColaboradorModal.tsx:22-25`): nome vazio → "Informe o nome"; e-mail sem `@` → "Informe um
   email válido". Cargo padrão: Colaborador.
8. **Criar** chama `POST /v1/convites` (nome, e-mail, papel). **(muda)** em vez da senha temporária, o cartão "Colaborador
   criado!" mostra o **link de convite** com o botão de copiar ("Link copiado") e o texto "Passe este link para a pessoa.
   Ela cria a própria senha ao abrir; o link vale 72 horas." (A DEFINIR 2).
9. **E-mail já cadastrado** → `409` → "Já existe uma conta com esse email" (`NovoColaboradorModal.tsx:29-31`).
10. **Convidado ainda não aceitou:** A DEFINIR 6.
11. **Foto:** iniciais no círculo (`EquipePage.tsx:19-21`); Gravatar: A DEFINIR 3.

### Cenários de falha (padrão proposto)

12. **Primeira execução:** escritório só com o dono → grade com um cartão.
13. **Sessão vencida:** `401` → tela de login (spec 002).
14. **Repetição:** convidar o mesmo e-mail duas vezes com convite vivo → devolve o mesmo estado sem criar outro
    usuário (`Idempotency-Key` e `ON CONFLICT` da 002).
15. **Limite:** 20 convites/hora por escritório (002) → `429` "Muitos convites seguidos; tente daqui a pouco."
16. **Atendente chama a rota de convite** → `403`.

## Fora do escopo

- **Tarefas e observações** (`useTarefas`, tabelas `tarefas`, `tarefa_observacoes`): módulo Meu Painel.
- **Trocar papel, desativar, reenviar convite** pela tela: o NM ONE não tem (A DEFINIR 4).
- **Senha temporária** e conta criada pelo navegador do admin: saem (risco acima).
- **Gerenciar áreas Jurídico/Empresarial por pessoa:** todo escritório tem as duas (spec 032, decisão 1).

## Dados

Módulo dono: **usuario** (spec 002). Nada a migrar (decisão 015).

- **Se A DEFINIR 1 = sim:** migration nova troca o `CHECK` de `usuarios.papel` e de `convites.papel` para
  `('admin','gestor','atendente')`. `gestor` passa no `x-papel: atendente` e não no `admin` até uma spec dar poder a
  ele. Migration só para frente; a 0030 não se edita (trava de migration).
- Nenhuma tabela nova. `GET /v1/equipe` lê `usuarios WHERE tenant_id = $1 AND ativo ORDER BY nome`
  (índice `idx_usuarios_tenant_id_nome`, já existe).

## Contrato

| Caso de uso | Rota | `x-auth` | `x-papel` | `x-tenant` | `x-limites` | `x-externos` | `x-agente` | Substitui | Parte |
|---|---|---|---|---|---|---|---|---|---|
| Ver a equipe | `GET /v1/equipe` | `sessao` | `atendente` | `sessao` | 60/min por sessão | — | `sim`: o agente diz ao cliente quem é o advogado responsável (só nome e papel) — A DEFINIR 7 | `useTeamProfiles`, `useTarefas` | A |
| Convidar | `POST /v1/convites` (já existe, 002) | `sessao` | `admin` | `sessao` | 20/hora por tenant | — | `nao` (002) | `useCriarColaborador` | B |

Resposta de `GET /v1/equipe`: `{ itens: [{ id, nome, papel, tarefasConcluidas: integer | null }] }`. A resposta de
`POST /v1/convites` já traz o link uma única vez (002, cenário 16).

## Front

Em `web/src/features/equipe/` (`api/`, `componentes/`, `index.ts`), rota TanStack Router `/equipe`.
`supabase.auth` (`useAuth`) some: a sessão é a da 002; `isAdmin` vem do `GET /v1/sessao`.

| NM ONE | Entra como |
|---|---|
| `src/pages/EquipePage.tsx` (89) | rota + `grade-da-equipe`, `cartao-do-colaborador` |
| `src/components/equipe/NovoColaboradorModal.tsx` (122) | `novo-colaborador`, com o link de convite no lugar da senha |
| `useTeamProfiles`, `useCriarColaborador` | `api/` com o cliente gerado |
| `useTarefas`, `useAuth`, `useUserRole`, `lib/gravatar.ts` | não entram (Meu Painel, sessão da 002; Gravatar pela A DEFINIR 3) |
| `PageHeader`, `use-toast` | casca comum (030/032) |

## Riscos

- **Mudança visível no modal** (link no lugar da senha). Mitigação: mesmo layout e mesmos botões; só o rótulo e o valor
  mudam; o Thiago decide (A DEFINIR 2).
- **Listar a equipe para atendente** expõe nomes da equipe a toda a equipe: igual ao NM ONE; sem e-mail.
- **Reverter:** dois PRs; a migration de papel é só para frente (o valor novo pode ficar sem uso).

## Valor e medição

Tela existente, sem mudança visível além do convite.

- **Loop de valor:** escritório contrata → admin convida → pessoa abre o link e entra → aparece na grade e nos
  seletores de responsável dos outros módulos.
- **Hipótese:** com o convite pela tela, o admin dá acesso sem passar senha por fora.
- **Métrica principal:** tela igual ao NM ONE nos 4 estados, nas capturas do PR.
- **Métricas de proteção:** zero conta criada sem convite; zero `admin` criado por não admin; teste de tenant passando.
- **Eventos:** `convite_enviado` (papel), `convite_aceito`; sem nome nem e-mail.
- **Linha de base:** primeira medição. **Comparar em:** 30 dias.

## Como medir

% de convites aceitos em 72 h e tempo entre convidar e aceitar.

## Critérios de aceitação

- Cada cenário vira teste (Go para tenant, papel e campos da resposta; Vitest + MSW na tela).
- `pnpm fronteira`, `scripts/trava-front.py` e as travas do CI passam.
- Captura lado a lado com o NM ONE em cada estado, anexada ao PR 040-B.

## A DEFINIR (resumo para o Thiago)

1. Cargo "Gestor" (o NM 2.0 só tem admin e atendente) → **proposta:** criar `gestor`, com os poderes de atendente por enquanto.
2. Senha temporária → **proposta:** link de convite da spec 002 no mesmo cartão, com botão de copiar.
3. Foto pelo Gravatar (manda o hash do e-mail a terceiro) → **proposta:** só iniciais, sem Gravatar.
4. Desativar, trocar papel e reenviar convite na tela → **proposta:** fora agora (o NM ONE não tem); spec própria.
5. Tarefas concluídas sem módulo de tarefas → **proposta:** "—" até o Meu Painel chegar.
6. Convidado que não aceitou → **proposta:** não aparece na grade até aceitar.
7. Agente lê a equipe (`x-agente`) → **proposta:** sim, só nome e papel.
