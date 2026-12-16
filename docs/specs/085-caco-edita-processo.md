# 085 — Caco corrige sozinho o processo e o cadastro do cliente

- **Status:** aprovada pelo Thiago (ordem de 02/12/2026)
- **Pedido:** "o Caco editar e corrigir sozinho informações do processo e do cadastro do cliente".

## Escopo
- `atualizar_cadastro_cliente`: telefone, email, endereco, cep, cpfCnpj, rg, profissao, estadoCivil (`clientes`).
- `atualizar_processo`: vara, tribunal, parteContraria, area, situacao, sistema, posicaoCliente, numeroCnj (`processos`,
  só processo ligado à pasta). Classe e fase não existem na tabela: fora.
- Correção grava antes/depois em `clientes_historico` com autor "Caco" e `caco_acoes` tipo `editar_campo`; Desfazer volta o valor antigo.
- Campo já preenchido e `fonteCerta=false`: não sobrescreve, abre pendência `divergencia` (desfazível). Homônimo nunca é fonte certa.
- Depois de guardar documento, o prompt manda comparar CNJ, vara, tribunal, parte contrária e contato e corrigir.
- Sem migration; nenhum valor vai para o log.

## Agente integrado
Agentic Feature: o Caco corrige; a equipe supervisiona pelo histórico e pelo Desfazer. Não apaga nem muda responsável.
Teste: `api/internal/agente/caco_editar_test.go`.
