# 012 — Provedor de embedding da base de conhecimento

- **Status:** aprovada pelo Thiago em 25/10/2026 ("OpenAI", na pergunta da spec 022; "aprovado" à spec)
- **Contexto:** a spec 022 busca no material do escritório por similaridade (pgvector, decisão 000). A Anthropic
  (decisão 010) não oferece embedding; é peça nova (AGENTS.md, princípio 7).

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Provedor | OpenAI, chave da plataforma em env (`OPENAI_API_KEY`), incluída na assinatura como a 010 | Chave por escritório (BYOK) e vários provedores, como no nm-connect (`lib/ai/embeddings/chave.ts`) |
| Modelo | `text-embedding-3-small`, `vector(1536)`; o modelo é gravado em cada versão da base e a busca só compara vetores do mesmo modelo | Gemini e Voyage (Thiago, 25/10) |
| Onde mora | Um pacote em `back/internal/plataforma/`, atrás de interface pequena, como o provedor de IA | Chamada espalhada pelos módulos |
| Índice | HNSW `vector_cosine_ops` | Busca linear do nm-connect |
| Custo | Tokens gravados por indexação | Custo invisível |

## Consequências

- Trocar de modelo refaz a base de todos os escritórios (spec 022, cenário 8 detecta).
- Sem a chave, a base fica `sem_credencial` e sai aviso na Central; o agente segue sem a ferramenta de consulta.
- O conteúdo enviado é material do escritório, não conversa do WhatsApp; conferir os termos de dados da API da OpenAI antes do 1º escritório.
- Na VPS a chave entra no `.env` que o `nm-api.service` carrega (`EnvironmentFile=%h/nm2/.env`), junto da
  `ANTHROPIC_API_KEY` (decisão 011); o modelo está no `.env.example`. A extração de PDF usa o `pdftotext` do poppler,
  o mesmo do MinutoNM: a VPS precisa do pacote `poppler-utils`.
