# 011 — MinutoNM: ler o PDF, editar e exportar a minuta

- **Status:** aprovada pelo Thiago em 25/10/2026 ("ok vamos la")
- **Contexto:** a parte (a) da spec 019 lê o processo em PDF (item 2), anonimiza antes da IA (item 7) e abre a minuta
  num editor com timbrado, versões e exportação para `.docx` e PDF (item 8). Nada disso existe no NM 2.0, e cada um é
  peça nova (AGENTS.md, princípio 7). O texto do PDF precisa estar no servidor antes de ir à IA, senão a anonimização
  não alcança o processo.

## Decisão

| Assunto | Decisão | Descartado |
|---|---|---|
| Texto do PDF | `pdftotext` (poppler) na imagem da API, por `exec.CommandContext` com timeout, como o `ffmpeg` da decisão 008; no Xavi já está instalado (poppler 26.08) | Mandar o PDF direto ao Claude (o dado sai sem anonimizar); biblioteca Go de PDF (cobre mal PDF de tribunal) |
| PDF digitalizado | `tesseract` com o idioma `por` (pacote `tesseract-data-por` no Xavi, falta instalar), página a página, só quando o `pdftotext` volta vazio | OCR do provedor de IA (dado sai sem anonimizar) |
| Anonimização | Em Go, no módulo `minutas`: CPF, CNPJ, RG, telefone, e-mail e CEP por padrão (regex com dígito verificador); nomes e endereço que já estão na ficha do contato, por correspondência exata; marcador `[NOME_0001]`, tabela de volta só em memória durante a geração | Modelo próprio de reconhecimento de nome (o tarja-1 é um modelo treinado; fora do alcance da parte a) |
| Editor | TipTap (`@tiptap/react`, `@tiptap/starter-kit`), no front; a minuta é guardada como o JSON dele, cada salvamento é uma versão | `contenteditable` à mão (desfazer, colar do Word e lista quebram); Lexical (menos extensões prontas para documento) |
| Exportar `.docx` | Gerado em Go com `archive/zip` e o XML do Word escrito à mão a partir do JSON do TipTap (parágrafo, título, negrito, itálico, lista, timbrado como imagem do cabeçalho) | Biblioteca de docx (dependência para um formato que a stdlib monta) |
| Exportar PDF | No navegador: página de impressão com o timbrado e "Salvar como PDF" | Gerar PDF no servidor (Chrome headless ou biblioteca: peça pesada sem ganho) |

## Consequências

- A imagem da API ganha `poppler-utils` e `tesseract-ocr-por`; o CI instala os dois para o teste de extração.
- No Xavi: `sudo pacman -S --needed tesseract-data-por` antes do merge da parte (a).
- Anonimização por regex e ficha não pega nome que não está na ficha: a tela avisa "confira nomes de terceiros" e o
  item segue `A DEFINIR` para processo em segredo de justiça.
- Duas dependências novas no front (`@tiptap/react`, `@tiptap/starter-kit`), justificadas no PR (`rules/seguranca.md`).
- Voltar atrás: o módulo `minutas` é isolado; tirar o item do menu e a migration de volta.
