// Conversor "Imagem para PDF" e o PDF do scanner (NM ONE src/lib/documentos/conversores.ts:486
// e EscanerDocumento.tsx gerarPdf).
import { carregarImagem, renderizarPagina, type FiltroDoScanner, type Rotacao } from "./imagem";
import { imagensParaPdf, jpegDoCanvas, type PaginaImagem } from "./pdf-de-imagens";

export type Progresso = (fracao: number) => void;

export async function imagensDeArquivosParaPdf(
  arquivos: File[],
  aoProgredir?: Progresso,
): Promise<Blob> {
  const paginas: PaginaImagem[] = [];
  for (const [i, arquivo] of arquivos.entries()) {
    const canvas = await carregarImagem(arquivo, 2200);
    paginas.push(await jpegDoCanvas(canvas, 0.85));
    aoProgredir?.((i + 1) / arquivos.length);
  }
  return imagensParaPdf(paginas, 10);
}

export interface PaginaDoScanner {
  origem: HTMLCanvasElement;
  rotacao: Rotacao;
  filtro: FiltroDoScanner;
}

export async function paginasDoScannerParaPdf(paginas: PaginaDoScanner[]): Promise<Blob> {
  const imagens: PaginaImagem[] = [];
  for (const p of paginas) {
    const canvas = renderizarPagina(p.origem, p.rotacao, p.filtro, 1750);
    imagens.push(await jpegDoCanvas(canvas, p.filtro === "colorido" ? 0.8 : 0.72));
  }
  return imagensParaPdf(imagens, 0);
}
