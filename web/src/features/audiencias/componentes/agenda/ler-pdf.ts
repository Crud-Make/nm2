import { MAXIMO_DO_TEXTO } from "../../api/preparo-ia";

// o texto do processo é extraído aqui e vai pronto ao servidor (spec 079, cenário 5); mesma leitura do
// ler-anexo.ts da produção jurídica, copiada porque uma feature não importa outra
const MINIMO_DO_PDF = 40;
export const SEM_TEXTO = "Este PDF não tem texto selecionável. Cole o texto do processo.";

export type Leitura = { ok: true; texto: string } | { ok: false; motivo: string };

export async function lerPdf(arquivo: File): Promise<Leitura> {
  if (!arquivo.name.toLowerCase().endsWith(".pdf")) {
    return { ok: false, motivo: "Escolha um arquivo PDF." };
  }
  try {
    const texto = await textoDoPdf(arquivo);
    return texto.length < MINIMO_DO_PDF ? { ok: false, motivo: SEM_TEXTO } : { ok: true, texto };
  } catch {
    return { ok: false, motivo: "Não foi possível abrir o PDF." };
  }
}

// o pdfjs é pesado: só baixa quando alguém escolhe um PDF
async function textoDoPdf(arquivo: File): Promise<string> {
  const [pdfjs, worker] = await Promise.all([
    import("pdfjs-dist"),
    import("pdfjs-dist/build/pdf.worker.min.mjs?url"),
  ]);
  pdfjs.GlobalWorkerOptions.workerSrc = worker.default;
  const doc = await pdfjs.getDocument({ data: await arquivo.arrayBuffer() }).promise;
  const partes: string[] = [];
  let tamanho = 0;
  for (let i = 1; i <= doc.numPages && tamanho <= MAXIMO_DO_TEXTO; i++) {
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
  return partes.join("\n").slice(0, MAXIMO_DO_TEXTO).trim();
}
