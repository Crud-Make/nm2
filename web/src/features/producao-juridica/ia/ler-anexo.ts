// o texto do anexo é lido aqui e vai pronto ao servidor (spec 034, item 19; decisão 019)
export const MAXIMO_DO_ANEXO = 24000;
const MINIMO_DO_PDF = 40;

export type Leitura = { ok: true; nome: string; texto: string } | { ok: false; motivo: string };

export const ACEITOS = ".pdf,.txt,.md,.rtf";

export async function lerAnexo(arquivo: File): Promise<Leitura> {
  const nome = arquivo.name;
  const extensao = nome.toLowerCase().split(".").pop() ?? "";
  if (!["pdf", "txt", "md", "rtf"].includes(extensao)) {
    return { ok: false, motivo: "Anexe um arquivo .pdf, .txt, .md ou .rtf." };
  }
  try {
    if (extensao === "pdf") {
      const texto = await textoDoPdf(arquivo);
      if (texto.length < MINIMO_DO_PDF) {
        return {
          ok: false,
          motivo: "Este PDF parece ser digitalizado (imagem). A IA não consegue ler o texto dele.",
        };
      }
      return { ok: true, nome, texto };
    }
    const texto = (await arquivo.text()).slice(0, MAXIMO_DO_ANEXO).trim();
    if (texto === "") return { ok: false, motivo: "Não consegui extrair texto deste arquivo." };
    return { ok: true, nome, texto };
  } catch {
    return { ok: false, motivo: "Não foi possível ler este arquivo." };
  }
}

// o pdfjs é pesado: só baixa quando alguém anexa um PDF
async function textoDoPdf(arquivo: File): Promise<string> {
  const [pdfjs, worker] = await Promise.all([
    import("pdfjs-dist"),
    import("pdfjs-dist/build/pdf.worker.min.mjs?url"),
  ]);
  pdfjs.GlobalWorkerOptions.workerSrc = worker.default;
  const doc = await pdfjs.getDocument({ data: await arquivo.arrayBuffer() }).promise;
  const partes: string[] = [];
  let tamanho = 0;
  for (let i = 1; i <= doc.numPages && tamanho <= MAXIMO_DO_ANEXO; i++) {
    const conteudo = await (await doc.getPage(i)).getTextContent();
    const linha = conteudo.items
      .map((item) => ("str" in item ? item.str : ""))
      .join(" ")
      .replace(/\s+/g, " ")
      .trim();
    if (linha !== "") {
      partes.push(linha);
      tamanho += linha.length + 1;
    }
  }
  return partes.join("\n").slice(0, MAXIMO_DO_ANEXO).trim();
}
