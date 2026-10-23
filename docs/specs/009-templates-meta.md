# 009 — Templates da Meta

- **Status:** aprovada pelo Thiago em 23/10/2026 ("aprovo as specs 008 e 009")

## Definição do dono

- **A ideia** (mapa do produto, `docs/produto/features.md`, linha 7): "Criar, acompanhar a aprovação e enviar fora da janela".
- **Base** (Thiago, 23/10/2026): o nm-connect como base. Regras de `Crud-Make/nm-connect` (`lib/channels/meta/template-*`,
  `send-template*`, `erros-da-graph.ts`, `lib/channels/graph-parceiro/templates.ts`), testadas contra WABA real em 28/07.
- **Por quê:** padrão proposto. Fora da janela de 24 h só template sai (erro `131047`); hoje a tela só avisa "janela
  fechada" e a conversa morre.

## Comportamento esperado

**Ver e acompanhar**

1. **Lista espelhada.** O NM 2.0 lê os templates da conta do WhatsApp do escritório e mostra nome, idioma, categoria
   (Utilidade, Marketing, Autenticação) e situação (Aprovado, Em análise, Recusado com o motivo, Pausado, Desativado).
2. **Chave é nome + idioma:** `pt_BR` e `pt` são dois templates.
3. **Sumiu da Meta** vira "Desativado" na lista, nunca é apagado.
4. **Atualiza** ao abrir a tela e a cada 30 min (a Meta também avisa por webhook `message_template_status_update`).

**Criar**

5. **Admin cria** com nome, idioma, categoria e o texto com variáveis `{{1}}`, `{{2}}` (ou nomeadas); sai "Em análise".
6. **Editar** devolve para análise; **apagar** exige o idioma (apagar só pelo nome apaga todas as variantes) e avisa onde
   o template é usado.

**Enviar fora da janela**

7. **Janela fechada** troca a caixa de mensagem por "Enviar template": escolhe um **Aprovado**, preenche as variáveis
   (o formulário vem dos parâmetros que o próprio template declara, nunca digitado), vê a prévia e envia.
8. **Antes de enviar confere, nessa ordem:** o template ainda está aprovado, as variáveis estão completas; só então envia.
   Nada de "tentar e ver": a Meta cobra a entregue.
9. **Erros com texto ao atendente:** `132000` (quantidade de variáveis), `132012` (formato), `131047` (janela),
   `190` (token: a conexão cai, spec 007). Timeout não reenvia (pode ter entregado): fica "não enviada, tentar de novo".
10. **A IA também usa** (ferramenta `enviar_template`, autonomia `com-aprovacao`) quando a janela fechou.

## Fora do escopo

- Template com mídia no cabeçalho e carrossel (depois). Template no Instagram (não existe).

## Dados

Padrão proposto (dono: `whatsapp`): `templates_whatsapp` (tenant, `waba_id`, nome, idioma, categoria, situação,
motivo da recusa, `componentes jsonb`, `contrato_hash`, `sincronizado_em`), único `(tenant_id, waba_id, nome, idioma)`.

## API

- `GET /v1/templates` (atendente; `x-agente: listar_templates`, executar), `POST /v1/templates` (admin; `nao`),
  `DELETE /v1/templates/{id}` (admin; `nao`), `POST /v1/conversas/{id}/mensagens/template` (atendente;
  `enviar_template`, com-aprovacao; evento `mensagem.enviada.v1`).

## Riscos

- Aprovação é da Meta (minutos a dias): fora do nosso controle, só mostramos a situação.
- Marketing custa mais que Utilidade (preço da Meta 2026): a tela mostra a categoria.

## Valor e medição

- **Que trabalho manual elimina:** abrir o Gerenciador da Meta para criar e reenviar fora da janela.
- **Métrica principal:** conversas com janela fechada que voltaram a ter resposta do cliente após o template.
- **Proteção:** erros `132000`/`132012` (devem ser zero, o formulário vem do template).
- **Eventos:** `template.enviado.v1`, `template.situacao_mudou.v1`.
