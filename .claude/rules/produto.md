# Princípio do produto: zero trabalho manual

Regra do Thiago (23/10/2026): **o CRM elimina todo trabalho manual de atendimento, follow-up e informações.**

- **Atendimento:** quem responde o cliente é o agente de IA; o humano só entra quando o agente passa a conversa.
- **Follow-up:** o sistema cobra sozinho, no prazo, sem ninguém lembrar (dentro da janela da Meta ou por template).
- **Informações:** ficha, etapa do funil, etiquetas e resumo se preenchem pela conversa; ninguém digita o que o cliente já disse.

Como aplicar em toda spec e tela:
- Perguntar "que trabalho manual isto elimina?" na seção "Valor e medição"; feature que cria trabalho manual novo precisa de motivo escrito.
- Tela é para **supervisionar e decidir** o que o agente não resolveu, não para fazer o trabalho na mão.
- Ação manual que continuar existindo (responder, mover etapa, editar ficha) também é ferramenta do agente (`x-agente`, decisão 007).

## Toda feature nova tem agente integrado

Regra do Thiago (31/10/2026: "tem que ter agente integrado"). Toda spec nova traz a seção **"Agente integrado"**
com o tipo e o que o agente faz nela, e a entrega só fecha com o agente ligado e testado (não basta `x-agente` no contrato):

| Tipo | Quando |
|---|---|
| **Agentic Feature** | o agente executa a tarefa e decide sozinho; a tela só supervisiona |
| **AI-Powered Feature** | a IA potencializa o trabalho da pessoa (sugere, resume, preenche, classifica) |
| **Agent-Based Feature** | a feature é construída sobre um ou mais agentes (o agente é o produto) |
| **Agentic Workflow** | um fluxo de vários passos executado por agentes (ex.: cobrar, lembrar, acompanhar) |
| **Multi-Agent Feature** | vários agentes especializados dividem o trabalho e passam a vez entre si |
| **Embedded AI Agent** | um agente embutido na tela da feature, que a pessoa aciona ali |

- A seção diz: o tipo, as ferramentas (`x-agente`) que o agente ganha, o que ele **não** pode fazer e o teste que prova.
- Feature sem agente (ex.: login, tela de configuração) só com o motivo escrito na seção e o "aprovado" do Thiago na spec.
- Migração do NM ONE: a tela vem igual, mas a spec da parte diz qual agente entra junto ou em qual parte seguinte.
