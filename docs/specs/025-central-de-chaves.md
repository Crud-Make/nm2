# 025 — Central de chaves da plataforma

- **Status:** aprovada pelo Thiago em 28/10/2026 ("aprovado")

## Definição do dono

- **Quem usa:** o Thiago, dono da plataforma. Admin e atendente de escritório não veem.
- **Por quê:** "nao era melhor ter uma opcao de chave la"; "tipo ter uma central so de chave?" (Thiago, 28/10/2026).
- **A ideia:** trocar as chaves dos provedores de IA pela tela, sem entrar na VPS para editar o `.env`.
- **Quais chaves:** "as 2" (Thiago, 28/10): `ANTHROPIC_API_KEY` (agentes, decisão 010) e `OPENAI_API_KEY` (base de
  conhecimento, decisão 012); depois, a terceira, `MINUTAS_ANTHROPIC_API_KEY` do MinutoNM (spec 019, item 19; Thiago,
  28/10/2026: "Terceira chave na tela"). As da Meta, `CHAVE_CIFRA` e `MIDIA_CHAVE_URL` ficam no `.env`.
- **Quem é dono da plataforma:** lista de e-mails em env, `DONOS_PLATAFORMA`, com `thiago@teste.local` (padrão proposto, aprovado com a spec).

## Problema

Hoje a chave só entra pelo `.env` da VPS, por ssh, e a API precisa reiniciar. Sem a chave, o agente não liga e a base fica
`sem_credencial` (specs 018 e 022); o Thiago depende de terminal para resolver.

## Comportamento esperado

1. **Dado** um dono da plataforma, **quando** abre "Chaves", **então** vê Anthropic e OpenAI com estado (configurada,
   faltando, inválida), os 4 últimos caracteres, a origem (tela ou `.env`) e a data da última troca; nunca a chave inteira.
2. **Dado** uma chave nova, **quando** salva, **então** o servidor testa no provedor com uma chamada barata (Anthropic: listar
   modelos; OpenAI: listar modelos) e só grava se o provedor aceitar; grava cifrada (`plataforma/cifra`, sem tenant: dado
   associado fixo `plataforma:<provedor>`).
3. **Dado** uma chave recusada pelo provedor (401/403), **então** 422 com "o provedor recusou a chave"; a anterior segue valendo.
4. **Dado** o provedor fora do ar no teste, **então** 503 com "não deu para testar agora"; nada é gravado.
5. **Dado** uma chave salva, **então** a próxima chamada ao provedor já usa a nova, sem reiniciar a API (lida com cache curto, até 60 s).
6. **Dado** nenhuma chave no banco, **então** vale a do `.env`; com as duas, vale a da tela.
7. **Dado** "remover" a chave da tela, **então** volta a valer a do `.env` (ou fica faltando).
8. **Dado** a chave faltando ou recusada numa chamada real, **então** o aviso da Central (spec 013, `agente_falhou` /
   `conhecimento_sem_chave`) leva o dono para "Chaves".
9. **Dado** um usuário que não é dono da plataforma (inclusive admin de escritório), **então** a rota dá 404 e o menu não mostra "Chaves".
10. **Dado** qualquer troca, **então** o log registra quem trocou, qual provedor e quando, nunca a chave.
11. **Dado** a conta da OpenAI sem crédito ou no teto de gasto (correção do 503, 27/12/2026), **quando** uma chamada real volta com
    esse código, **então** a tela mostra `sem_credito`, não "configurada"; a próxima chamada com 200 limpa.
12. **Dado** a troca da chave `openai`, **quando** o servidor testa, **então** gera um embedding mínimo e uma resposta mínima, as
    funções que o sistema usa; a do MinutoNM, só a resposta mínima. Não lista modelos (muda o cenário 2): essa rota pede uma
    permissão que o sistema não usa e recusava chave restrita válida. Sem crédito, 422 "a conta do provedor está sem crédito" e nada é gravado.
13. **Dado** o Caco sem resposta porque a chave falta, foi recusada ou está sem crédito, **então** a conversa diz a causa e a quem
    pedir, em vez de "tente de novo em instantes".
14. **Dado** uma chave válida que o provedor não deixa usar (28/12/2026), **quando** o servidor testa, **então** o 422 diz o motivo em vez de
    "recusou a chave": falta permissão para conversar (Responses) ou para a base (Embeddings), projeto sem acesso ao modelo, ou acesso
    bloqueado (IP ou região). O log leva a rota, o status e o código do provedor; nunca a chave nem a mensagem dele.
15. **Dado** o teste que falhou (28/12/2026), **então** o title do 422 e do 503 termina com etapa, modelo, HTTP e código do provedor (sem code,
    o type), ex.: "[etapa Embeddings, modelo text-embedding-3-small, HTTP 401, código invalid_api_key]"; nunca a chave nem a resposta bruta.

## Fora do escopo

- Chaves da Meta, `CHAVE_CIFRA` (cifraria a si mesma) e `MIDIA_CHAVE_URL` (interna).
- Chave por escritório (BYOK): a IA segue incluída na assinatura (decisão 010).
- Painel de dono da plataforma além desta tela.

## Dados

Módulo dono: `api/internal/plataforma/chaves/`.
- `chaves_plataforma` (`provedor` anthropic|openai PK, `cifrada` bytea, `final` text 4 caracteres, `trocada_por` e-mail,
  `trocada_em`). Sem `tenant_id`: é da plataforma, não de um escritório (exceção registrada na decisão nova).
- Corrida: `INSERT ... ON CONFLICT (provedor) DO UPDATE`; última gravação vence.

## API

- `GET /v1/plataforma/chaves`, `PUT /v1/plataforma/chaves/{provedor}`, `DELETE /v1/plataforma/chaves/{provedor}`:
  `x-auth` sessão, `x-papel` dono da plataforma (novo), `x-tenant: nenhum`, `x-externos: [anthropic, openai]` no PUT,
  `x-agente: nao` (segredo não passa por agente).

## Riscos

- Peça nova: papel de dono da plataforma e tabela sem tenant — decisão 013 a escrever.
- `CHAVE_CIFRA` perdida torna as chaves gravadas ilegíveis: volta a valer o `.env` (cenário 6), com log sem a chave; sem aviso na Central, porque a chave da plataforma não tem escritório para receber o aviso (decidido na entrega, 28/10).
- Volta atrás: apagar a linha da tabela; o `.env` continua valendo.

## Valor e medição

- **Loop de valor:** chave falta → aviso na Central → "Chaves" → cola e testa → agente volta a responder.
- **Hipótese:** trocar a chave pela tela leva menos de 1 minuto e não exige ssh.
- **Métrica principal:** tempo do aviso de chave faltando até a chave aceita.
- **Métricas de proteção:** turnos com falha por chave; trocas recusadas pelo provedor.
- **Eventos:** `chave.trocada.v1` (provedor, origem; sem a chave).
- **Linha de base:** hoje depende de ssh (primeira medição).
- **Comparar em:** na próxima troca de chave.

## Como medir

Log `chave.trocada.v1` e o horário do aviso correspondente na Central.
