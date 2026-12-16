#!/usr/bin/env bash
# Lembra a sessão principal, a cada pedido, de dividir o trabalho em vários agentes em paralelo (Thiago, 16/12/2026).
echo '{"hookSpecificOutput":{"hookEventName":"UserPromptSubmit","additionalContext":"Regra do Thiago (16/12/2026): nunca trabalhe sozinho em pedido de código. Divida o pedido por fronteira (banco, back, front, cada integração) e lance vários agentes em paralelo na mesma mensagem, cada um no próprio worktree; a sessão principal só orquestra, integra e responde. Um agente só quando a mudança for de poucas linhas."}}'
