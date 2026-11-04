# 019 — Texto do PDF extraído no navegador

- **Status:** aprovada pelo Thiago (04/11/2026)
- **Contexto:** a aba IA Jurídica (spec 034, item 19) anexa `.pdf` e manda o texto já extraído no navegador, como o NM ONE
  (`src/lib/pdf-texto.ts`). O `web/` não tinha leitor de PDF; é dependência nova (AGENTS.md, princípio 7).

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Biblioteca | `pdfjs-dist` 6.4.299, versão exata (a mesma família do NM ONE, `^6.2.108`) | Ler o PDF à mão: o navegador e a stdlib não extraem texto de PDF; nada no projeto faz isso no front |
| Carga | `import()` dinâmico, só quando a pessoa anexa um PDF na aba; o resto do sistema não baixa nada | Import estático no bundle principal |
| Worker | `pdf.worker.min.mjs` servido pelo Vite (`?url`), do próprio domínio | Worker de CDN (CSP e offline) |
| Escaneado | Menos de 40 caracteres de texto: a tela avisa que o PDF parece digitalizado e não anexa | Mandar vazio para a IA |
| Onde extrair | No navegador | `pdftotext` no servidor (decisão 011): contraria a spec 034, item 19, e exigiria upload na rota |

## Consequências

- Peso: `pdf.min.mjs` ~400 KB e o worker ~1 MB (sem gzip), baixados só no primeiro PDF anexado.
- PDF digitalizado não é lido aqui (sem OCR no navegador); a pessoa recebe o aviso.
