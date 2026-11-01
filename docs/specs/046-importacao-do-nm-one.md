# 046 — Importação dos dados do NM ONE (MVP Jurídico)

- **Status:** rascunho
- **Base:** decisão 015 (NM ONE vira o front), 003 (dados), 008 (mídia); medição de 31/10
  (`docs/migracao/medicao/2026-10-31.md`, CAP-011 bloqueante); Thiago, 01/11: "MVP só Jurídico", "spec da importação já".
- **Mapa do NM ONE:** consultor-nm-one em 01/11, sobre `~/Documents/pedro/nm-one` (migrations em `supabase/migrations/`,
  citadas abaixo como `M/`).

## Definição do dono

- **Quem usa:** o escritório Novaes Machado, uma vez, na virada do NM ONE para o NM 2.0.
- **Por quê:** sem os dados de hoje o escritório teria de digitar tudo de novo (contra `rules/produto.md`).
- **A ideia:** "o que falta pra migrar o sistema todo? o prazo diminui drasticamente" (Thiago, 01/11).
- **O que a pessoa vê:** no dia da virada, entra no NM 2.0 e encontra clientes, processos, audiências, prazos e peças
  como estavam no NM ONE; um relatório diz o que entrou, o que ficou de fora e por quê.

## Problema

O NM 2.0 não tem nenhum dado do escritório. O NM ONE tem 87 tabelas (`docs/arquitetura/mapa.md:6` de lá), uma
organização só ("Escritório Novaes Machado", `M/20261027_organizacoes.sql:123-137`) e regras diferentes: enums em outro
formato, número de processo sem validação, duplicatas em CPF e número, arquivos no Storage com caminho antigo.

## Comportamento esperado

### Como roda

1. Um **comando** em Go (`api/cmd/importa-nm-one`), não uma rota: lê um **dump** do Postgres do NM ONE (só leitura) e
   grava no tenant de destino. Roda primeiro em **ensaio** (lê, converte, valida, escreve o relatório, não grava) e
   depois de verdade.
2. **Idempotente:** guarda o id de origem de cada linha (`importacoes_nm_one`: tabela, id de origem, id no NM 2.0);
   rodar de novo não duplica e acrescenta só o que é novo — permite importar na véspera e de novo no dia da virada.
3. Tudo de uma tabela numa transação; falha numa linha vai ao relatório com o motivo e não derruba as outras.
4. **Relatório** (arquivo e resumo no fim): por tabela, lidas / importadas / puladas, com o motivo de cada pulada. Sem
   dado pessoal no relatório (só ids de origem).

### O que entra (MVP Jurídico), na ordem das chaves

5. **Usuários:** `profiles` + `organizacao_membros` → `usuarios` (papel `admin` → admin; `manager`/`attendant` →
   atendente). Senha: ver A DEFINIR 1. Mapa de ids cobre `profiles.id` e `auth.users.id` (alguns campos apontam para um,
   outros para o outro).
6. **Contatos:** `leads` que têm cliente (via `clientes.lead_id`) → `contatos` (canal whatsapp, telefone como id
   externo). Grupo (`is_group`) não entra.
7. **Clientes (pasta):** `clientes` → `clientes` + `clientes_contatos`. Converte área ('Cível' → `civel`…), urgência
   ('baixa' → `sem_pressa`, nulo → `normal`), `titulo_demanda`/`descricao_demanda` → `titulo`/`descricao`.
8. **Processos:** `processos` → `processos`, número normalizado para 20 dígitos; ligado ao contato pela pasta.
9. **Movimentações e prazos:** `processo_movimentacoes` → `movimentacoes` (origem manual) e `movimentacoes_recebidas`
   → `movimentacoes` (origem e-mail) + `prazos` (prazo já calculado entra como está).
10. **Audiências e barema:** `audiencias` + `audiencia_barema_itens` → `audiencias` + `itens_barema_audiencia`
    ('adiada' → `redesignada`; tipo livre por tabela de/para, o resto `outras`).
11. **Produção jurídica:** `producao_modelos`, `producao_favoritos`, `producao_documentos` → tabelas da 034.
12. **Tarefas:** `tarefas` + `tarefa_observacoes` → `tarefas` (045-A), origem `pessoa`.
13. **Arquivos:** objetos dos buckets `cliente-anexos` e `processo-movimentacoes` copiados para o armazenamento do NM
    2.0 (decisão 008) com caminho novo; ver A DEFINIR 5.

### Regras de conversão (padrão proposto)

14. **Duplicatas:** CPF/CNPJ repetido em `clientes` → mantém a pasta mais antiga e relata as outras; número de processo
    repetido → mantém o mais antigo, relata o resto.
15. **Número fora do CNJ** (INSS administrativo, "Reclame Aqui"): não entra como processo; vai ao relatório.
16. **Campo obrigatório no NM 2.0 vazio no NM ONE** (`criado_por` nulo etc.): usa o usuário "Importação NM ONE"
    (criado pelo comando, sem login).
17. **Datas sem fuso** (`date`): dia em São Paulo, como a 0060 do NM 2.0.
18. Barema concluído sem responsável ou data → concluído com a data da importação e o responsável da audiência.

### Cenários de falha (padrão proposto)

19. **Primeira execução:** tenant vazio → importa tudo; tenant com dado que não veio da importação → o comando para e
    pergunta (não mistura).
20. **Dump ilegível ou de outra versão:** para antes de gravar, com a tabela e a coluna que faltam.
21. **Arquivo que não existe mais no Storage:** registro do anexo entra marcado "arquivo não encontrado"; relatório.
22. **Repetição:** rodar de novo não duplica (mapa de ids); linha alterada no NM ONE depois da primeira carga é
    atualizada.
23. **Falha no meio:** tabelas já feitas ficam; rodar de novo continua.

## Fora do escopo

- Funil, marketing, financeiro, BI, equipe, chat interno, agente de vendas, recebimentos previdenciários (pós-MVP).
- Conversas antigas do WhatsApp (`lead_messages`): vieram de API não oficial (UAZAPI); ver A DEFINIR 4.
- Testemunhas, pautas, barema da pasta do cliente e anexos da pasta: dependem de 033-B/D e 031-C/D, que ainda não
  existem no NM 2.0; entram quando essas partes chegarem (o comando ganha a tabela).
- `lead_tasks`, `lembretes`, mural de `avisos` do NM ONE.

## Agente integrado

- **Tipo:** nenhum — é uma carga única de dados, sem decisão a tomar.
- **Motivo (para o Thiago aprovar):** a importação não atende cliente nem decide nada; é a condição para os agentes
  (atendimento, Orquestrador, Tarefas) terem o histórico real. Os eventos **não** são publicados na carga (senão o
  Orquestrador e o agente de Tarefas reagiriam a fatos antigos como se fossem novos).

## Dados

- Módulo dono: `importacao` (novo, só o comando). Tabela `importacoes_nm_one` (`tenant_id`, `tabela_origem`,
  `id_origem`, `id_destino`, `importado_em`, `atualizado_em`), `UNIQUE (tenant_id, tabela_origem, id_origem)`.
- Grava pelas funções dos módulos donos quando existem; onde só há query interna, o comando ganha uma função de carga
  exportada no módulo dono (nunca SQL direto em tabela alheia).

## API

Nenhuma rota. Comando de terminal, rodado por quem tem acesso à VPS.

## Riscos

- **Dado pessoal em trânsito:** o dump tem CPF, RG, endereço e documentos; fica só na VPS/Xavi, apagado depois da
  carga; nunca no repositório nem no chat.
- **Conversão errada:** o ensaio e o relatório vêm antes; conferência por amostra com o escritório.
- Volta atrás: apagar o tenant de destino e rodar de novo (a carga é repetível).

## Valor e medição

- **Trabalho manual eliminado:** redigitar a carteira inteira.
- **Métrica principal:** % de linhas do MVP importadas (meta > 98%; o resto explicado no relatório).
- **Proteção:** zero duplicata no NM 2.0; amostra de 20 pastas conferida pelo escritório sem diferença.

## Como medir

Relatório do comando (lidas × importadas × puladas) e a conferência por amostra.

## A DEFINIR (padrão proposto)

1. **Senhas:** Proposta: todos redefinem a senha no primeiro acesso (link por e-mail); não trazemos o hash do Supabase.
2. **Como pegar os dados:** Proposta: você (ou o Pedro) gera um dump do Postgres do Supabase do NM ONE (`pg_dump` só
   leitura) e põe na VPS; o comando lê de lá. Precisa de acesso ao projeto Supabase do NM ONE.
3. **Duplicatas** (CPF e número de processo): manter a mais antiga e relatar. Proposta: sim.
4. **Conversas antigas do WhatsApp:** não importar (API não oficial, outro número). Proposta: não.
5. **Arquivos:** copiar `cliente-anexos` e `processo-movimentacoes` já nesta spec, guardando o registro para quando
   031-D existir. Proposta: sim, copiar agora.
6. **Data da virada:** importar na véspera (ensaio + carga) e de novo no dia. Proposta: sim.
