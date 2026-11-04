// Imagens JPEG -> PDF, uma por página A4, em pé ou deitada conforme a foto, centralizada
// (NM ONE src/lib/documentos/conversores.ts:465). Escrito à mão sobre o formato PDF 1.4
// (imagem com filtro DCTDecode): o NM ONE usava jsPDF, que não está nas dependências daqui.

export interface PaginaImagem {
  jpeg: Uint8Array;
  largura: number;
  altura: number;
}

const A4 = { curto: 595.28, longo: 841.89 };
const PONTOS_POR_MM = 72 / 25.4;

export function imagensParaPdf(paginas: PaginaImagem[], margemMm = 0): Blob {
  if (paginas.length === 0) throw new Error("Nenhuma página para gerar o PDF.");
  const partes: (string | Uint8Array)[] = [];
  const posicoes: number[] = [];
  let tamanho = 0;
  const escrever = (p: string | Uint8Array) => {
    partes.push(p);
    tamanho += typeof p === "string" ? p.length : p.byteLength;
  };
  const objeto = (n: number, corpo: (string | Uint8Array)[]) => {
    posicoes[n] = tamanho;
    escrever(`${n} 0 obj\n`);
    corpo.forEach(escrever);
    escrever("\nendobj\n");
  };

  escrever("%PDF-1.4\n");
  const filhos = paginas.map((_, i) => `${3 + i * 3} 0 R`).join(" ");
  objeto(1, ["<< /Type /Catalog /Pages 2 0 R >>"]);
  objeto(2, [`<< /Type /Pages /Kids [${filhos}] /Count ${paginas.length} >>`]);
  paginas.forEach((p, i) => objetosDaPagina(p, 3 + i * 3, margemMm * PONTOS_POR_MM, objeto));

  const total = 3 + paginas.length * 3;
  const inicioXref = tamanho;
  const linhas = posicoes.slice(1).map((pos) => `${String(pos).padStart(10, "0")} 00000 n \n`);
  escrever(`xref\n0 ${total}\n0000000000 65535 f \n${linhas.join("")}`);
  escrever(`trailer\n<< /Size ${total} /Root 1 0 R >>\nstartxref\n${inicioXref}\n%%EOF\n`);
  return new Blob(partes.map(paraBytes), { type: "application/pdf" });
}

function objetosDaPagina(
  p: PaginaImagem,
  n: number,
  margem: number,
  objeto: (n: number, corpo: (string | Uint8Array)[]) => void,
) {
  const deitada = p.largura > p.altura;
  const W = deitada ? A4.longo : A4.curto;
  const H = deitada ? A4.curto : A4.longo;
  const escala = Math.min((W - margem * 2) / p.largura, (H - margem * 2) / p.altura);
  const w = p.largura * escala;
  const h = p.altura * escala;
  const desenho = `q ${num(w)} 0 0 ${num(h)} ${num((W - w) / 2)} ${num((H - h) / 2)} cm /Im0 Do Q`;
  objeto(n, [
    `<< /Type /Page /Parent 2 0 R /MediaBox [0 0 ${num(W)} ${num(H)}] `,
    `/Resources << /XObject << /Im0 ${n + 1} 0 R >> >> /Contents ${n + 2} 0 R >>`,
  ]);
  objeto(n + 1, [
    `<< /Type /XObject /Subtype /Image /Width ${p.largura} /Height ${p.altura} `,
    `/ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /DCTDecode /Length ${p.jpeg.byteLength} >>\nstream\n`,
    p.jpeg,
    "\nendstream",
  ]);
  objeto(n + 2, [`<< /Length ${desenho.length} >>\nstream\n${desenho}\nendstream`]);
}

const num = (v: number) => (Math.round(v * 100) / 100).toString();

// Todo texto do PDF aqui é ASCII: um caractere vira um byte.
function paraBytes(p: string | Uint8Array): Uint8Array<ArrayBuffer> {
  if (typeof p !== "string") return new Uint8Array(p);
  const bytes = new Uint8Array(p.length);
  for (let i = 0; i < p.length; i++) bytes[i] = p.charCodeAt(i);
  return bytes;
}

/** Bytes do JPEG de um canvas, para entrar no PDF. */
export async function jpegDoCanvas(
  canvas: HTMLCanvasElement,
  qualidade: number,
): Promise<PaginaImagem> {
  const blob = await new Promise<Blob | null>((ok) => canvas.toBlob(ok, "image/jpeg", qualidade));
  if (!blob) throw new Error("Não foi possível preparar a imagem.");
  return {
    jpeg: new Uint8Array(await blob.arrayBuffer()),
    largura: canvas.width,
    altura: canvas.height,
  };
}
