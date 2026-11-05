export type FiltroDoScanner = "documento" | "colorido" | "pb";

/** Leitura de vetor com índice já conferido pelo laço. */
const ler = (a: ArrayLike<number>, i: number): number => a[i] ?? 0;

export function contexto(
  canvas: HTMLCanvasElement,
  leituraFrequente = false,
): CanvasRenderingContext2D {
  const ctx = canvas.getContext("2d", { willReadFrequently: leituraFrequente });
  if (!ctx) throw new Error("Este navegador não consegue tratar imagens.");
  return ctx;
}

export function aplicarFiltro(
  ctx: CanvasRenderingContext2D,
  w: number,
  h: number,
  filtro: FiltroDoScanner,
) {
  const imagem = ctx.getImageData(0, 0, w, h);
  const d = imagem.data;
  const luz = luzSemSombra(d, w, h);
  const esticar = tabelaDeEsticar(luz.histograma, w * h, filtro);
  if (filtro === "colorido") pintarColorido(d, luz.ganho, esticar);
  else if (filtro === "documento") pintarDocumento(d, luz.lum, esticar);
  else pintarPretoEBranco(d, luz.lum, esticar);
  ctx.putImageData(imagem, 0, 0);
}

interface Luz {
  ganho: Float32Array;
  lum: Uint8ClampedArray;
  histograma: Uint32Array;
}

function luzSemSombra(d: Uint8ClampedArray, w: number, h: number): Luz {
  const total = w * h;
  // Luminância de cada pixel.
  const bruta = new Uint8ClampedArray(total);
  for (let i = 0, p = 0; i < total; i++, p += 4) {
    bruta[i] = (ler(d, p) * 77 + ler(d, p + 1) * 150 + ler(d, p + 2) * 29) >> 8;
  }
  // Tira a sombra: divide cada pixel pela luz que chega naquele pedaço da
  // folha. Foto de celular sempre tem um lado mais escuro (a mão, o próprio
  // aparelho); sem isso, esse lado sai cinza enquanto o outro fica branco.
  const fundo = iluminacaoDaFolha(bruta, w, h);
  const ganho = new Float32Array(total);
  const lum = new Uint8ClampedArray(total);
  const histograma = new Uint32Array(256);
  for (let i = 0; i < total; i++) {
    ganho[i] = 255 / Math.max(ler(fundo, i), 24);
    lum[i] = Math.min(255, ler(bruta, i) * ler(ganho, i));
    const v = ler(lum, i);
    histograma[v] = ler(histograma, v) + 1;
  }
  return { ganho, lum, histograma };
}

function tabelaDeEsticar(histograma: Uint32Array, total: number, filtro: FiltroDoScanner) {
  const percentil = (q: number) => {
    const alvo = total * q;
    let soma = 0;
    for (let v = 0; v < 256; v++) {
      soma += ler(histograma, v);
      if (soma >= alvo) return v;
    }
    return 255;
  };
  // Papel ≈ o tom que cobre a maior parte da folha; tinta ≈ o 1% mais escuro.
  //
  // A tinta NUNCA pode ficar colada no papel. Em folha com pouco texto (RG,
  // página quase vazia) o 1% mais escuro ainda é papel — e esticar papel→papel
  // pintava a folha inteira de PRETO. Por isso a tinta fica no mínimo 70 tons
  // abaixo do papel.
  const papel = Math.max(1, percentil(filtro === "colorido" ? 0.97 : 0.9));
  const tinta = Math.max(0, Math.min(percentil(0.01), papel - 70));
  // Tabela pronta: esticar o intervalo tinta→papel para 0→255.
  const esticar = new Uint8ClampedArray(256);
  for (let v = 0; v < 256; v++) esticar[v] = ((v - tinta) * 255) / (papel - tinta);
  return esticar;
}

function pintarColorido(d: Uint8ClampedArray, ganho: Float32Array, esticar: Uint8ClampedArray) {
  for (let i = 0, p = 0; p < d.length; i++, p += 4) {
    const g = ler(ganho, i);
    d[p] = ler(esticar, Math.min(255, ler(d, p) * g) | 0);
    d[p + 1] = ler(esticar, Math.min(255, ler(d, p + 1) * g) | 0);
    d[p + 2] = ler(esticar, Math.min(255, ler(d, p + 2) * g) | 0);
  }
}

// Curva que escurece os meios-tons: letra fina ganha corpo, papel continua branco.
function pintarDocumento(d: Uint8ClampedArray, lum: Uint8ClampedArray, esticar: Uint8ClampedArray) {
  const curva = new Uint8ClampedArray(256);
  for (let v = 0; v < 256; v++) curva[v] = 255 * Math.pow(ler(esticar, v) / 255, 1.35);
  pintarCinza(d, lum.length, (i) => ler(curva, ler(lum, i)));
}

// Preto e branco: limiar de Otsu sobre a imagem já esticada.
function pintarPretoEBranco(
  d: Uint8ClampedArray,
  lum: Uint8ClampedArray,
  esticar: Uint8ClampedArray,
) {
  const hist = new Uint32Array(256);
  for (let i = 0; i < lum.length; i++) {
    const v = ler(esticar, ler(lum, i));
    hist[v] = ler(hist, v) + 1;
  }
  const limiar = otsu(hist, lum.length);
  pintarCinza(d, lum.length, (i) => (ler(esticar, ler(lum, i)) > limiar ? 255 : 0));
}

function pintarCinza(d: Uint8ClampedArray, total: number, tom: (i: number) => number) {
  for (let i = 0, p = 0; i < total; i++, p += 4) {
    const v = tom(i);
    d[p] = v;
    d[p + 1] = v;
    d[p + 2] = v;
  }
}

/**
 * Mapa da luz que chega em cada ponto da folha.
 *
 * A folha é dividida em blocos; em cada bloco, o pixel mais claro é o papel
 * (a tinta é sempre mais escura que o papel em volta). Esses valores são
 * esticados de volta ao tamanho da foto com suavização — vira um "degradê de
 * luz" que acompanha a sombra.
 */
function iluminacaoDaFolha(lum: Uint8ClampedArray, w: number, h: number): Uint8ClampedArray {
  const colunas = Math.max(4, Math.min(32, Math.round(w / 40)));
  const linhas = Math.max(4, Math.round((colunas * h) / w));
  const bw = w / colunas;
  const bh = h / linhas;

  const maximo = new Uint8ClampedArray(colunas * linhas);
  for (let y = 0; y < h; y++) {
    const by = Math.min(linhas - 1, (y / bh) | 0);
    for (let x = 0; x < w; x++) {
      const bx = Math.min(colunas - 1, (x / bw) | 0);
      const b = by * colunas + bx;
      const v = ler(lum, y * w + x);
      if (v > ler(maximo, b)) maximo[b] = v;
    }
  }

  const pequeno = document.createElement("canvas");
  pequeno.width = colunas;
  pequeno.height = linhas;
  const cp = contexto(pequeno);
  const dados = cp.createImageData(colunas, linhas);
  for (let b = 0; b < maximo.length; b++) {
    const p = b * 4;
    dados.data[p] = ler(maximo, b);
    dados.data[p + 1] = ler(maximo, b);
    dados.data[p + 2] = ler(maximo, b);
    dados.data[p + 3] = 255;
  }
  cp.putImageData(dados, 0, 0);

  const grande = document.createElement("canvas");
  grande.width = w;
  grande.height = h;
  const cg = contexto(grande, true);
  cg.imageSmoothingEnabled = true;
  cg.imageSmoothingQuality = "high";
  cg.drawImage(pequeno, 0, 0, w, h);
  const esticado = cg.getImageData(0, 0, w, h).data;

  const fundo = new Uint8ClampedArray(w * h);
  for (let i = 0; i < fundo.length; i++) fundo[i] = ler(esticado, i * 4);
  return fundo;
}

/** Limiar que melhor separa tinta de papel (método de Otsu). */
function otsu(histograma: Uint32Array, total: number): number {
  let somaTotal = 0;
  for (let v = 0; v < 256; v++) somaTotal += v * ler(histograma, v);

  let somaFundo = 0;
  let pesoFundo = 0;
  let melhor = 0;
  let limiar = 128;

  for (let t = 0; t < 256; t++) {
    pesoFundo += ler(histograma, t);
    if (!pesoFundo) continue;
    const pesoFrente = total - pesoFundo;
    if (!pesoFrente) break;
    somaFundo += t * ler(histograma, t);
    const mediaFundo = somaFundo / pesoFundo;
    const mediaFrente = (somaTotal - somaFundo) / pesoFrente;
    const entre = pesoFundo * pesoFrente * (mediaFundo - mediaFrente) ** 2;
    if (entre > melhor) {
      melhor = entre;
      limiar = t;
    }
  }
  return limiar;
}
