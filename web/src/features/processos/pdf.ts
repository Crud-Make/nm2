// o texto do comprovante é lido aqui e vai pronto ao servidor, como no NM ONE (lib/pdf-texto.ts; spec 055-B);
// mesma leitura do ler-anexo.ts da produção jurídica, copiada porque uma feature não importa outra
const MAXIMO = 24000;
const MINIMO_DO_PDF = 40;

export type Leitura = { ok: true; nome: string; texto: string } | { ok: false; motivo: string };

export async function lerAnexo(arquivo: File): Promise<Leitura> {
  if (!arquivo.name.toLowerCase().endsWith(".pdf")) {
    return { ok: false, motivo: "Envie o comprovante em PDF." };
  }
  try {
    const texto = await textoDoPdf(arquivo);
    if (texto.length < MINIMO_DO_PDF) {
      return {
        ok: false,
        motivo:
          "Este PDF parece ser um documento escaneado (imagem), sem texto que dê para ler. Cadastre os dados à mão por enquanto.",
      };
    }
    return { ok: true, nome: arquivo.name, texto };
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
  for (let i = 1; i <= doc.numPages && tamanho <= MAXIMO; i++) {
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
  return partes.join("\n").slice(0, MAXIMO).trim();
}
