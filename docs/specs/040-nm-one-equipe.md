# 040 — Migração do NM ONE: Equipe (`/equipe`)

- **Status:** aprovada pelo Thiago em 31/10/2026 ("aprovado as 6 specs"; propostas dos A DEFINIR mantidas)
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
4. No NM ONE a conta nasce na hora com senha temporária mostrada na tela; no NM 2.0 o acesso nasce por convite, que
   **ainda não existe na main** e entra nesta spec (040-B).

## Tamanho (raspagem)

- **Front:** 8 arquivos, 944 linhas, nenhum acima de 250. Do módulo: `EquipePage` (89) e `NovoColaboradorModal`
  (122); o resto é casca comum ou de outro módulo (`useTarefas`, `useAuth`, `useUserRole`, `gravatar`).
- **Tabelas:** 3 (`profiles`, e `tarefas` e `tarefa_observacoes`, do Meu Painel, só para contar concluídas).
- **RPC, edge function, storage, tempo real:** nenhum. **Pagamento externo:** nenhum.

## O que o NM 2.0 já cobre (referência, não se refaz)

| NM ONE | NM 2.0 | Falta |
|---|---|---|
| `profiles` (nome, cargo, foto) | `usuarios` (`back/banco/migrations/0030_cria_usuarios_e_sessoes.sql`: nome, e-mail, papel `CHECK IN ('admin','atendente')`, ativo) | papel `gestor` (migration nova); foto: só iniciais |
| `useTeamProfiles` lê todos, qualquer pessoa logada (`src/hooks/useUserRole.ts:54-66`) | `GET /v1/usuarios` (`contrato/openapi.yaml:6088`, `x-papel: atendente`, `x-agente: nao`; `back/internal/usuario/equipe.go`): ativos do escritório por nome, só id, nome e papel | `gestor` no enum de `UsuarioDaEquipe.papel` |
| `useCriarColaborador`: `signUp` no navegador + senha temporária (`useUserRole.ts:68-120`) | **nada na main:** sem tabela, rota nem código de convite (a 0030 só cria `usuarios` e `sessoes`) | convites inteiros: tabela, rotas e link único (040-B) |
| papel `admin` decide botões (`useUserRole.ts:21-44`) | `x-papel` no servidor, `403` | nada |
| — | consulta à equipe pelo agente (spec 021) | nada: cobre o agente, por isso `GET /v1/usuarios` segue `x-agente: nao` |
| contagem de tarefas concluídas (`EquipePage.tsx:25-31`) | o NM 2.0 não tem tarefas (spec 026, Fora do escopo) | fora do contrato; a tela mostra "—" |

## Problema

No NM ONE, criar colaborador é um `signUp` feito **no navegador do admin**, e o cargo é gravado pela própria conta
nova logo depois (`useUserRole.ts:92-114`): o comentário diz que "o próprio dono da conta pode alterar o próprio
perfil" (`:84-91`). Se a política de `profiles` deixa a pessoa alterar a própria linha, **qualquer conta pode se dar
o cargo `admin`**. A senha temporária usa `Math.random` (`:68-71`) e aparece na tela para ser passada adiante. A
lista da equipe é lida por qualquer autenticado de qualquer escritório (política de `profiles` em
`20260114203424_*.sql`). No NM 2.0 a leitura já está resolvida (`GET /v1/usuarios`, por tenant, sem e-mail); a conta
nova por convite ainda não existe e entra aqui.

## Divisão em partes

Duas partes de ~400 linhas ou menos; a B pode virar duas (API e tela) se passar disso.

| Parte | O que entra | Depende de |
|---|---|---|
| **040-A** | Migration do papel `gestor`; `gestor` no enum do contrato; tela `/equipe` só de leitura sobre `GET /v1/usuarios` | spec 002, spec 031 (rota da equipe) |
| **040-B** | Convites: tabela `convites`, `POST /v1/convites`, `POST /v1/convites/aceitar`, tela de aceite com senha; "Adicionar colaborador" | 040-A |

## Comportamento esperado

### 040-A. Leitura da equipe

1. **Listar.** **Dado** uma pessoa logada, **quando** abre `/equipe`, **então** a tela chama `GET /v1/usuarios` (já na
   main) e vê os usuários **ativos** do próprio escritório, por nome, com id, nome e papel; nunca e-mail, senha ou
   dado de sessão.
2. **Rótulos.** **Dado** o papel, **quando** o cartão é mostrado, **então** `admin` → "Administrador", `gestor` →
   "Gestor", `atendente` → "Colaborador" (`EquipePage.tsx:13-17`).
3. **Busca.** **Dado** a grade carregada, **quando** a pessoa digita "ana", **então** ficam os nomes com "ana" sem
   diferenciar maiúscula, filtrados na tela como lá (`EquipePage.tsx:33-36`); nenhum → "Nenhum colaborador encontrado".
4. **Tarefas concluídas.** **Dado** qualquer cartão, **quando** é mostrado, **então** o número dá lugar a "—"; não há
   campo no contrato até o módulo de tarefas existir. Decidido (Thiago, 31/10, seguiu as propostas).
5. **Tenant.** **Dado** usuários em A e B, **quando** alguém de A lista, **então** não vem ninguém de B (teste de
   `equipe_test.go` cobre; a 040 acrescenta o caso com `gestor`).
5a. **Gestor.** **Dado** um usuário `gestor`, **quando** chama rota `x-papel: atendente`, **então** passa; **quando**
    chama rota `x-papel: admin`, **então** `403`. **Dado** a lista, **então** `papel` pode vir `gestor`.

### 040-B. Tela e convite

6. **Botão.** **Dado** um admin, **quando** abre `/equipe`, **então** vê "Adicionar colaborador"; **dado** outro papel,
   **então** não vê (`EquipePage.tsx:48-52`), e a rota responde `403` mesmo assim (`x-papel: admin`).
7. **Validação.** **Dado** o modal, **quando** grava com nome vazio, **então** "Informe o nome"; **quando** o e-mail não
   tem `@`, **então** "Informe um email válido" (`NovoColaboradorModal.tsx:22-25`); o servidor repete a validação →
   `422`. Cargo padrão: Colaborador.
8. **Convidar.** **Dado** um admin, **quando** grava nome, e-mail e papel, **então** `POST /v1/convites` cria o convite
   com um token aleatório de 32 bytes (`crypto/rand`), guarda só o hash SHA-256, vale 72 h, e devolve o link uma única
   vez; **(muda)** o cartão "Colaborador criado!" mostra o link no lugar da senha, com o botão de copiar ("Link
   copiado") e o texto "Passe este link para a pessoa. Ela cria a própria senha ao abrir; o link vale 72 horas."
   Decidido (Thiago, 31/10, seguiu as propostas).
9. **Aceitar.** **Dado** um link vivo, **quando** a pessoa abre e cria a senha, **então** `POST /v1/convites/aceitar`
   cria o usuário no tenant e com o papel do convite, marca o convite usado e abre a sessão (spec 002); **dado** link
   vencido, usado ou desconhecido, **então** `410` "Este convite não vale mais. Peça outro ao administrador.", sem
   dizer qual dos três.
10. **E-mail já cadastrado.** **Dado** usuário com o e-mail, **quando** o admin convida, **então** `409` "Já existe uma
    conta com esse email" (`NovoColaboradorModal.tsx:29-31`).
11. **Convidado ainda não aceitou.** **Dado** convite vivo, **quando** a grade é mostrada, **então** a pessoa não aparece
    até aceitar. Decidido (Thiago, 31/10, seguiu as propostas).
11a. **Foto.** **Dado** qualquer cartão, **então** iniciais no círculo (`EquipePage.tsx:19-21`), sem Gravatar. Decidido
    (Thiago, 31/10, seguiu as propostas).

### Cenários de falha (padrão proposto)

12. **Primeira execução.** **Dado** escritório só com o dono, **quando** abre `/equipe`, **então** grade com um cartão.
13. **Sessão vencida.** **Dado** sessão vencida, **quando** a tela chama a API, **então** `401` e volta ao login
    (spec 002).
14. **Repetição.** **Dado** convite vivo para o e-mail, **quando** o admin convida de novo (ou repete com a mesma
    `Idempotency-Key`), **então** `200` com `{ id, email, papel, expiraEm }` do convite que já existe, **sem** o link
    (ele só sai uma vez) e sem criar outro convite nem usuário; `UNIQUE (tenant_id, email) WHERE usado_em IS NULL`
    com `ON CONFLICT DO NOTHING` + leitura. Para mandar outro link, espera vencer (reenviar está fora).
15. **Limite.** **Dado** 20 convites na última hora no escritório, **quando** o admin convida, **então** `429` "Muitos
    convites seguidos; tente daqui a pouco."
16. **Papel.** **Dado** atendente ou gestor, **quando** chama `POST /v1/convites`, **então** `403`.

## Fora do escopo

- **Tarefas e observações** (`useTarefas`, tabelas `tarefas`, `tarefa_observacoes`): módulo Meu Painel.
- **Trocar papel, desativar, reenviar convite** pela tela: o NM ONE não tem; spec própria (Decidido, Thiago, 31/10,
  seguiu as propostas).
- **Senha temporária** e conta criada pelo navegador do admin: saem (risco acima).
- **Gerenciar áreas Jurídico/Empresarial por pessoa:** todo escritório tem as duas (spec 032, decisão 1).

## Dados

Módulo dono: **usuario** (spec 002). Nada a migrar (decisão 015).

- **Gestor (040-A):** migration nova troca o `CHECK` de `usuarios.papel` para `('admin','gestor','atendente')`; a 0030
  não se edita (trava de migration). Impacto no `x-papel`: a hierarquia passa a `admin > gestor > atendente`; `gestor`
  passa onde a rota pede `atendente` e leva `403` onde pede `admin`, até uma spec dar poder a ele. O código que compara
  papel (middleware de `x-papel`, sessão e `GET /v1/sessao`) e o enum `UsuarioDaEquipe.papel` do contrato recebem o
  valor novo. Testes de papel: `gestor` em rota `atendente` (passa), em rota `admin` (`403`), e o teste de inventário
  que confere os papéis aceitos.
- **Convites (040-B), tabela nova `convites`:** tenant_id, id `uuidv7()`, nome, email, papel (mesmo `CHECK` de
  `usuarios`), token_hash `bytea` UNIQUE, criado_por → `usuarios`, criado_em, expira_em, usado_em. Índices:
  `UNIQUE (tenant_id, email) WHERE usado_em IS NULL`, `(tenant_id, criado_em)` para o limite por hora. Aceitar é uma
  transação: `UPDATE convites SET usado_em = now() WHERE token_hash = $1 AND usado_em IS NULL AND expira_em > now()
  RETURNING` + `INSERT usuarios`; sem linha → `410`. Token só em hash; o link nunca vai a log.
- A leitura reusa a query `ListarEquipe` de `back/internal/usuario/queries.sql` (ativos por nome); nenhuma rota nova.

## Contrato

| Caso de uso | Rota | `x-auth` | `x-papel` | `x-tenant` | `x-limites` | `x-externos` | `x-agente` | Substitui | Parte |
|---|---|---|---|---|---|---|---|---|---|
| Ver a equipe | `GET /v1/usuarios` (**já existe**, `contrato/openapi.yaml:6088`; só o enum ganha `gestor`) | `sessao` | `atendente` | `sessao` | 120/min por sessão | — | `nao`, como está: a consulta à equipe da spec 021 cobre o agente | `useTeamProfiles` | A |
| Convidar | `POST /v1/convites` (nova) | `sessao` | `admin` | `sessao` | 20/hora por tenant; corpo 4 KB | — | `nao`: dar acesso ao sistema é decisão de pessoa | `useCriarColaborador` | B |
| Aceitar convite | `POST /v1/convites/aceitar` (nova; token + senha) | `publico` | — | pelo convite | 10/min por IP; corpo 4 KB | — | `nao`: credencial humana | — | B |

Sem rota `GET /v1/equipe` e sem `tarefasConcluidas`. `POST /v1/convites` → `201 { id, email, papel, expiraEm, link }`
(o link só aqui, uma vez); repetição → `200` sem `link` (cenário 14).

## Front

Em `web/src/features/equipe/` (`api/`, `componentes/`, `index.ts`), rota TanStack Router `/equipe`.
`supabase.auth` (`useAuth`) some: a sessão é a da 002; `isAdmin` vem do `GET /v1/sessao`.

| NM ONE | Entra como |
|---|---|
| `src/pages/EquipePage.tsx` (89) | rota + `grade-da-equipe`, `cartao-do-colaborador` |
| `src/components/equipe/NovoColaboradorModal.tsx` (122) | `novo-colaborador`, com o link de convite no lugar da senha |
| `useTeamProfiles`, `useCriarColaborador` | `api/` com o cliente gerado |
| `useTarefas`, `useAuth`, `useUserRole`, `lib/gravatar.ts` | não entram (Meu Painel, sessão da 002; sem Gravatar, Decidido 3) |
| `PageHeader`, `use-toast` | casca comum (030/032) |

## Riscos

- **Mudança visível no modal** (link no lugar da senha). Mitigação: mesmo layout e mesmos botões; só o rótulo e o valor
  mudam (Decidido, Thiago, 31/10).
- **Convite é porta de entrada nova** (rota pública de aceite). Mitigação: token de 32 bytes, só hash no banco, uso
  único, 72 h, limite por IP, resposta igual para vencido, usado ou desconhecido.
- **Papel novo quebra comparação de papel** espalhada. Mitigação: testes de papel do `gestor` e do inventário.
- **Listar a equipe para atendente** expõe nomes da equipe a toda a equipe: igual ao NM ONE; sem e-mail.
- **Reverter:** dois PRs; a migration de papel é só para frente (o valor novo pode ficar sem uso).

## Valor e medição

**É migração** de tela existente (decisão 015), sem mudança visível além do convite. O valor é o mesmo do NM ONE com
segurança: nenhuma senha passada por fora.

- **Trabalho manual que fica, com motivo:** convidar a pessoa e passar o link (dar acesso é decisão do admin; o envio
  por e-mail não existe no NM 2.0); a pessoa criar a própria senha (credencial humana).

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

## Decisões (antes A DEFINIR)

Decidido: o Thiago mandou seguir as propostas de todos (Thiago, 31/10, seguiu as propostas).

1. Cargo "Gestor" → Decidido: criar `gestor`, com os poderes de atendente por enquanto (Thiago, 31/10, seguiu as propostas).
2. Senha temporária → Decidido: link de convite no mesmo cartão, com botão de copiar; o convite é construído na 040-B (Thiago, 31/10, seguiu as propostas).
3. Foto pelo Gravatar → Decidido: só iniciais, sem Gravatar (Thiago, 31/10, seguiu as propostas).
4. Desativar, trocar papel e reenviar convite → Decidido: fora agora; spec própria (Thiago, 31/10, seguiu as propostas).
5. Tarefas concluídas → Decidido: "—" até o Meu Painel chegar, sem campo no contrato (Thiago, 31/10, seguiu as propostas).
6. Convidado que não aceitou → Decidido: não aparece na grade até aceitar (Thiago, 31/10, seguiu as propostas).
7. Agente lê a equipe → Decidido: reusa `GET /v1/usuarios` com `x-agente: nao`, como está; a consulta à equipe da spec
   021 já cobre o agente (Thiago, 31/10, seguiu as propostas).
