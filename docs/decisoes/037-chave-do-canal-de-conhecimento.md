# 037 — Chave de serviço para o canal de conhecimento

- **Data:** 21/12/2026
- **Contexto:** spec 099. O Claude precisa enviar bases aprovadas ao CACO sem sessão de navegador. Até aqui toda rota
  era `sessao`, `assinatura-meta` ou `publico`.

## Decisão

Novo tipo de autenticação no inventário: `x-auth: chave-canal`, com `x-tenant: chave-canal`.

- Cabeçalho `Authorization: Bearer nmcc_<43 caracteres base64url>` (32 bytes aleatórios de `crypto/rand`).
- O banco guarda só o SHA-256; a chave aparece uma vez para o admin que a gerou.
- O tenant e o autor vêm da linha da chave; nada do corpo escolhe o tenant.
- Escopo fixo: só as rotas `/v1/conhecimento/canal/servico/*`. Nenhuma outra rota
  aceita a chave.
- Revogável a qualquer hora; revogada, ou de quem deixou de ser admin ativo, dá 401 na próxima chamada.
- Limite de 30 chamadas por minuto por chave, antes do banco.

## Alternativas descartadas

- Repositório Git como fonte das bases: o repositório é **público**; a tabela de honorários e nomes da equipe não podem ir para lá.
- Google Drive: exige que o Thiago transfira cada arquivo.
- Sessão de usuário para o Claude: credencial de pessoa numa máquina de serviço, sem escopo.

## Consequência

A chave fica guardada no ambiente do Claude como segredo de rede (injetado pelo proxy, nunca no chat nem em arquivo).
Quem tem a chave só consegue gravar e consultar material interno do canal.
