# 017 — Sistema agentic integrado

- **Status:** aprovada pelo Thiago em 31/10/2026 ("aprovado a 017, segue a ordem"), com as propostas dos A DEFINIR
- **Pedido (Thiago, 31/10/2026):** "O NM 2 não é um CRM tradicional com IA adicionada. É um Sistema Agentic Integrado:
  todas as funcionalidades, módulos e processos interligados por uma arquitetura orientada a agentes de IA. A
  inteligência não fica isolada numa tela, botão ou módulo." Princípio: **tudo conectado, tudo com contexto, tudo pode
  colaborar.**
- **Base:** decisões 001 (comunicação por outbox no River), 003 (dados e tenant), 006 (backend), 007 (integração
  agêntica, `x-agente`), 010 (provedor de IA); regra "Toda feature nova tem agente integrado" (`rules/produto.md`).
- **Não muda:** um processo só, Postgres como fonte da verdade, River como fila, sem broker novo (001, 006).

## O que já existe (conferido no código em 31/10)

| Requisito do Thiago | No NM 2.0 hoje |
|---|---|
| Contratos explícitos entre módulos e agentes | `x-agente` em toda rota; teste reprova rota sem ele (007) |
| Agentes por domínio, troca entre eles | Agente de atendimento com papéis e roteador (`agente/roteador*.go`, `trocar_de_agente`) |
| Human-in-the-loop | `passar_ao_humano`, consulta à equipe (`agente/consulta_*.go`), autonomia `sugerir`/`com-aprovacao`/`executar` |
| Observabilidade e auditoria | Registro de cada turno com ferramentas e falhas (`agente/resumo_atendimentos.go`), `slog` com `tenant_id` |
| Idempotência, concorrência, erro explícito, isolamento | Regras de `rules/banco.md`, `rules/go.md` e testes de tenant em todo módulo |
| Integração externa | Meta, Google Agenda, Bacen, e-mail; webhook de saída (spec 017) |

## O que falta

1. **Eventos que outro módulo escuta.** Hoje 28 eventos (`documento_producao.gerado.v1`, `audiencia.item_barema_concluido.v1`…)
   só vão ao log. A 001 manda que nasçam na mesma transação, pela outbox do River; isso nunca foi ligado como canal
   comum. Sem isso, um módulo não reage ao outro e os agentes não colaboram.
2. **Agentes especializados além do atendimento** (Cliente, Vendas, Tarefas, Processos, Análise) e um **Orquestrador**.
3. **Memória do agente** além da conversa atual: o que ele aprendeu do cliente, com permissão por tenant e papel.

## Decisão (proposta)

| Assunto | Decisão | Descartado |
|---|---|---|
| Barramento de eventos | Tabela `eventos` (outbox) gravada na mesma transação do dado; um job River por assinante entrega. Nome `entidade.fato.vN`, `tenant_id`, chave de idempotência, só ids no corpo (nada de dado pessoal) | NATS/Kafka (001: só quando um módulo escalar separado); NOTIFY sem gravar (perde evento) |
| Quem assina | Assinatura declarada em código (`assina: [eventos]`) e conferida por teste contra o `evento` do contrato: evento declarado sem publicação, ou assinatura de evento inexistente, reprova | Assinatura em banco editável pela tela |
| Agentes por domínio | Cada agente é um módulo de `back/internal/agente/<dominio>`: papel, ferramentas (`x-agente` do dono) e eventos que escuta. Nenhum agente chama ferramenta fora do domínio dele; para isso pede ao Orquestrador | Um agente único com todas as ferramentas |
| Orquestrador | Recebe evento ou pedido de agente, decide qual agente age, registra a decisão. Começa por regra escrita (tabela evento → agente); IA só onde a regra não basta | Orquestrador 100% por IA desde o início (caro, difícil de testar) |
| Contexto compartilhado | Cada agente lê o contexto pelas funções exportadas do módulo dono (003), filtrado por tenant e papel; nunca SQL direto em tabela alheia | Visão única do banco para a IA |
| Memória | Persistente: tabela `memorias_agente` (tenant, cliente, fato curto, origem, validade), escrita só por ferramenta com evento. Contextual: a do turno, como hoje | Vetor com a conversa inteira (custo e dado pessoal) |
| Autonomia | Toda ação de agente vale o `autonomia` do contrato; `com-aprovacao` cria pendência na tela, nunca executa | Autonomia por `if` no código |
| Auditoria | Toda decisão de agente e do Orquestrador gravada (quem, evento de origem, ferramenta, resultado), visível na Central | Só log |

## Ordem para construir (cada item vira spec com "Agente integrado")

1. Barramento de eventos + teste contrato↔publicação, migrando os 28 eventos de log para a outbox.
2. Orquestrador por regra, com o primeiro fluxo do exemplo do Thiago: mensagem no WhatsApp → identifica o cliente →
   contexto da pasta (031) → pendência ou oportunidade → propõe tarefa (`com-aprovacao`).
3. Agente de Tarefas e agente de Processos (já há ferramentas: audiências, processos, prazos).
4. Memória persistente.
5. Agentes de Vendas e de Análise, junto das specs 036, 037 e 039.

## Consequências

- Toda feature passa a declarar o que publica e o que escuta; o PR mostra na "Integração agêntica".
- Mais escrita no banco (uma linha de evento por mudança); medir antes de otimizar.
- Agente errado vira pendência e auditoria, não ação silenciosa.

## A DEFINIR com o Thiago

1. A ordem acima está certa, ou o primeiro fluxo deve ser outro?
2. O Orquestrador começa por regra escrita (proposta) ou já com IA?
3. Memória do cliente: o cliente pode pedir para apagar? Proposta: sim, pela pasta, com evento (LGPD).
