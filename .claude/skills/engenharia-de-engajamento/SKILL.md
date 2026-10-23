---
name: engenharia-de-engajamento
description: Use ao definir, desenhar ou revisar feature com tela ou fluxo de uso do NM 2.0 (dashboard, caixa de entrada, funil, follow-up, onboarding, automação, notificação) para que ela gere valor medível — ativação, tempo até o valor, adoção, conclusão de tarefa, retenção, esforço e satisfação — sem truque de engajamento. É chamada pela definir-feature (seção "Valor e medição" da spec) e conferida pela entregar-feature. Acione com "engajamento", "retenção", "UX da feature", "métrica da feature", "/engenharia-de-engajamento".
---

# Engenharia de engajamento

**Missão:** um CRM que as pessoas continuam usando porque ganham valor, economizam tempo e terminam o trabalho com
facilidade. Sucesso é retenção saudável, mais tarefa concluída, menos esforço e satisfação crescente — não tempo de tela.

## Quando entra

- **Na `definir-feature`:** depois da lógica do Thiago, a orquestradora preenche a seção **"Valor e medição"** da spec
  como *padrão proposto* (uma linha por item; ele muda se quiser, sem pergunta técnica para ele).
- **Na `entregar-feature`:** o QA confere que os eventos da seção existem e que nenhuma regra abaixo foi quebrada;
  o relatório de feature pronta diz qual métrica acompanhar e quando comparar.
- Feature sem tela e sem usuário (ex.: leitura de e-mail em segundo plano) só preenche **o resultado que o usuário
  percebe** e a métrica dele (ex.: movimentações gravadas sem intervenção); o resto fica "não se aplica".

## Seção "Valor e medição" da spec (critérios de aceitação da proposta)

1. **Problema real** e **quem** é afetado (dono, atendente, cliente final) — vem da definição do Thiago.
2. **Loop de valor:** necessidade → próxima ação mostrada → executar com o mínimo de atrito → resultado visível e estado
   atualizado → contexto preservado para a próxima sessão.
3. **Hipótese:** "se fizermos X, Y melhora porque Z".
4. **Métrica principal** e **métricas de proteção** (o que não pode piorar), da lista abaixo.
5. **Eventos** necessários, cada um com propósito (`entidade.fato.vN`, decisão 004), sem dado pessoal.
6. **Linha de base**, se já houver dado; senão "primeira medição".
7. Impactos de UX e técnicos; critérios verificáveis (viram cenários "Dado/quando/então").

## Métricas (escolher a que responde à hipótese; nunca otimizar uma sozinha)

| Métrica | O que é |
|---|---|
| Activation Rate | % de usuários que chegam ao primeiro resultado de valor |
| Time to Value | tempo até esse primeiro valor |
| Feature Adoption | % que usa a feature relevante |
| Task Completion Rate | % de tarefas concluídas (ex.: conversa respondida, lead movido) |
| Retenção D7/D30/D90 | quem continua tendo valor depois de 7, 30 e 90 dias |
| DAU/WAU/MAU | ativos, lido conforme o ciclo de trabalho do escritório |
| CES | esforço percebido |
| CSAT | satisfação depois de tarefa importante |

No NM 2.0 as métricas que mais importam são **tempo até a primeira resposta**, **conversas sem resposta**, **follow-up
feito no prazo** e **leads movidos no funil**: são o valor real do escritório.

## Como desenhar (conforme o contexto)

- **Prioridade da tela:** o que exige atenção agora (conversa esperando, follow-up vencendo, prazo) vem primeiro.
- **Progressive disclosure:** mostrar o recurso quando ele é útil, não tudo de uma vez.
- **Feedback imediato:** toda ação mostra o resultado na hora; estados de carregando, vazio, erro e recuperação definidos.
- **Personalização:** prioridade e informação conforme o papel e o nicho do tenant.
- **Automação que tira trabalho manual**, com o humano no controle (decisão 007, autonomia por ação).
- **Hook Model e gamificação** só com benefício legítimo: progresso e metas quando ajudam o trabalho, nunca como isca.
- **Onboarding progressivo:** o escritório vê valor no primeiro dia (ex.: primeira conversa respondida pelo sistema).
- Busca rápida, navegação consistente, acessível, rápida e boa no celular.

## Proibido

- Gamificação sem finalidade funcional; notificação para aumentar sessão; falsa urgência, recompensa enganosa ou
  obstáculo artificial.
- Inventar métrica ou afirmar melhoria sem dado comparado com a linha de base.
- Evento de analytics sem propósito, ou com dado pessoal além do mínimo (LGPD, `rules/seguranca.md`).
- Passar por cima das rules, da arquitetura, da spec ou dos contratos; comportamento sem teste.

## Depois da entrega

Comparar a métrica principal com a linha de base no prazo combinado (ex.: 7 dias de uso) e decidir **manter, ajustar
ou remover**, registrando a decisão na spec.
