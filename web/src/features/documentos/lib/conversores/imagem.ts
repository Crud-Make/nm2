// Origem: NM ONE src/lib/documentos/imagem.ts.
/**
 * Tratamento das fotos do scanner.
 *
 * Foto de celular não é documento: o papel sai acinzentado, com sombra, e o
 * texto fica sem contraste. O filtro "Documento" corrige isso do jeito que os
 * apps de scanner fazem — acha o tom do papel e o tom da tinta na própria
 * foto e estica o intervalo entre os dois: o papel vira branco, o texto
 * escurece. Tudo no navegador, pixel a pixel, sem mandar a foto para fora.
 */

import { aplicarFiltro, contexto } from "./filtro";

export type FiltroDoScanner = "documento" | "colorido" | "pb";
export type Rotacao = 0 | 90 | 180 | 270;

/**
 * Abre a foto já na orientação certa (foto de celular vem "deitada" com uma
 * etiqueta dizendo como girar) e reduz para no máximo `maxLado` pixels —
 * foto de 12 MP deixaria o PDF com dezenas de MB sem ganhar leitura.
 */
export async function carregarImagem(arquivo: Blob, maxLado = 2400): Promise<HTMLCanvasElement> {
  let largura: number;
  let altura: number;
  let desenhar: (ctx: CanvasRenderingContext2D, w: number, h: number) => void;

  try {
    const bitmap = await createImageBitmap(arquivo, { imageOrientation: "from-image" });
    largura = bitmap.width;
    altura = bitmap.height;
    desenhar = (ctx, w, h) => {
      ctx.drawImage(bitmap, 0, 0, w, h);
      bitmap.close();
    };
  } catch {
    // Navegador antigo sem createImageBitmap: cai no <img>, que também respeita a orientação.
    const url = URL.createObjectURL(arquivo);
    const img = await new Promise<HTMLImageElement>((ok, falha) => {
      const i = new Image();
      i.onload = () => ok(i);
      i.onerror = () => falha(new Error("Não foi possível abrir esta imagem."));
      i.src = url;
    });
    largura = img.naturalWidth;
    altura = img.naturalHeight;
    desenhar = (ctx, w, h) => {
      ctx.drawImage(img, 0, 0, w, h);
      URL.revokeObjectURL(url);
    };
  }

  const escala = Math.min(1, maxLado / Math.max(largura, altura));
  const canvas = document.createElement("canvas");
  canvas.width = Math.max(1, Math.round(largura * escala));
  canvas.height = Math.max(1, Math.round(altura * escala));
  const ctx = contexto(canvas);
  // Fundo branco: PNG com transparência viraria preto no JPEG.
  ctx.fillStyle = "#ffffff";
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  desenhar(ctx, canvas.width, canvas.height);
  return canvas;
}

/** Gira, reduz e aplica o filtro. Retorna um canvas novo — a foto original fica intacta. */
export function renderizarPagina(
  origem: HTMLCanvasElement,
  rotacao: Rotacao,
  filtro: FiltroDoScanner,
  maxLado: number,
): HTMLCanvasElement {
  const escala = Math.min(1, maxLado / Math.max(origem.width, origem.height));
  const w = Math.max(1, Math.round(origem.width * escala));
  const h = Math.max(1, Math.round(origem.height * escala));
  const deitada = rotacao === 90 || rotacao === 270;

  const canvas = document.createElement("canvas");
  canvas.width = deitada ? h : w;
  canvas.height = deitada ? w : h;
  const ctx = contexto(canvas, true);

  ctx.translate(canvas.width / 2, canvas.height / 2);
  ctx.rotate((rotacao * Math.PI) / 180);
  ctx.drawImage(origem, -w / 2, -h / 2, w, h);
  ctx.setTransform(1, 0, 0, 1, 0, 0);

  aplicarFiltro(ctx, canvas.width, canvas.height, filtro);
  return canvas;
}
