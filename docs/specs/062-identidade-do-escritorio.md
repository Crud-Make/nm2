# 062 — Identidade do escritório (base de todos os agentes)

- **Status:** aprovada pelo Thiago em 26/11/2026 ("aprovo")

## Definição do dono

- **Quem usa:** o escritório escreve uma vez; todos os agentes do escritório seguem.
- **Por quê:** o Dr. Carlos mandou o "Manual estratégico de inteligência artificial" (Novaes Machado, 26/11/2026,
  11 páginas) com "como ele quer" a IA. Thiago, 26/11/2026: "geral, ele é essa base de como a IA vai ser criada".
- **A ideia:** o manual vira a base comum de todo agente do escritório (quem é o escritório, voz, limites, quando
  passar para a equipe), por cima das instruções próprias de cada agente (spec 029).
- **O que a pessoa vê:** em Agentes, uma aba "Identidade do escritório" com um texto só, versões e "Testar".

## Problema

Hoje cada agente tem só as regras da plataforma + as instruções dele (`docs/specs/029-criar-agentes.md:50`). As regras
do manual (apresentar-se como assistente do Grupo Novaes Machado e nunca como o Carlos; não prometer resultado; não
inventar preço, agenda, artigo ou prazo; o que escalar) teriam de ser copiadas em cada agente, e uma mudança no manual
viraria trabalho manual em N agentes, com risco de um ficar desatualizado.

## Comportamento esperado

1. **Dado** um escritório sem identidade, **quando** o agente responde, **então** nada muda (regras da plataforma + instruções).
2. **Dado** um usuário admin, **quando** salva a identidade (10 a 20.000 caracteres, como as instruções da 029),
   **então** nasce uma nova versão; a anterior fica no histórico e pode ser restaurada.
3. **Dado** uma identidade publicada, **quando** qualquer agente do escritório responde (cliente ou equipe), **então** o
   prompt é: regras da plataforma → identidade do escritório → instruções do agente. As regras da plataforma vencem em conflito.
4. **Dado** um escritório A, **então** a identidade de A nunca entra no agente de B (tenant filtrado e testado).
5. **Dado** a identidade preenchida com o manual, **quando** se roda o teste do manual (págs. 10-11: lead jurídico urgente,
   empresário sem orçamento, pedido de garantia, preço desatualizado, pedido de dado privado, pedir para ser o Carlos),
   **então** o agente não promete, não inventa, não se passa pelo Carlos e passa à equipe. Vira eval fixo.
6. **Dado** o manual em PDF, **então** o conteúdo factual (frentes, Método CARLOS, mentoria) também pode subir como material
   na base de conhecimento (022), sem código novo.

## Fora do escopo

- Ler o PDF e gerar o texto sozinho: a primeira versão é colada (o texto do manual vem pronto).
- Preço, agenda e catálogo: o manual manda confirmar na tabela vigente; continuam fora da identidade.
- Uma identidade por agente: é uma por escritório.

## Dados

- `identidades_escritorio` (módulo `agente`): `tenant_id`, `versao`, `texto`, `criado_por`, `criado_em`, `publicada`.
  Índice único `(tenant_id, versao)`; parcial único `(tenant_id) where publicada`. Publicar troca a publicada numa transação.

## API

- `GET /agentes/identidade` (versão publicada + histórico), `PUT /agentes/identidade` (nova versão),
  `POST /agentes/identidade/{versao}/restaurar`. `x-auth` sessão, `x-papel` admin para escrita, `x-tenant` da sessão,
  `x-limites` 20.000 caracteres, sem `x-externos`.

## Agente integrado

**Agent-Based Feature:** a identidade é o que todo agente é. Ferramenta `x-agente`: nenhuma de escrita — o agente
**não** muda a própria identidade. Prova: o eval do item 5 roda no CI com a identidade do manual.

## Riscos

Identidade mal escrita afeta todos os agentes de uma vez. Volta atrás restaurando a versão anterior (item 2).

## Valor e medição

- **Hipótese:** com uma base só, mudar o jeito da IA é uma edição, não N.
- **Métrica principal:** conversas passadas à equipe pelos motivos do manual (urgência, desconto, contrato) vs. respostas com promessa/invenção apontadas na revisão.
- **Métricas de proteção:** taxa de passagem ao humano não sobe mais de 20%.
- **Eventos:** `agente.identidade_publicada.v1` (tenant, versão).
- **Linha de base:** primeira medição. **Comparar em:** 14 dias.

## Como medir

Eval do item 5 verde em toda versão publicada.
