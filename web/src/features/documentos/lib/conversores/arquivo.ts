// Utilidades de arquivo do scanner e do conversor (NM ONE src/lib/documentos/arquivo.ts).

/** Entrega o arquivo para o navegador salvar, sem abrir aba nova. */
export function baixarArquivo(blob: Blob, nome: string) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = nome;
  document.body.appendChild(link);
  link.click();
  link.remove();
  // Dá tempo do download começar antes de liberar a memória.
  setTimeout(() => URL.revokeObjectURL(url), 5000);
}

/** 834 KB · 2,4 MB */
export function tamanhoLegivel(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  const mb = bytes / (1024 * 1024);
  return `${mb.toLocaleString("pt-BR", { maximumFractionDigits: 1 })} MB`;
}

export function nomeSemExtensao(nome: string): string {
  return nome.replace(/\.[^./\\]+$/, "");
}

/** "Documento escaneado 16-09-2026 14h32" */
export function nomeComData(prefixo: string, d = new Date()): string {
  const dois = (n: number) => String(n).padStart(2, "0");
  const data = `${dois(d.getDate())}-${dois(d.getMonth() + 1)}-${d.getFullYear()}`;
  return `${prefixo} ${data} ${dois(d.getHours())}h${dois(d.getMinutes())}`;
}

/** Celular ou tablet: a tela é de toque. Decide entre abrir a câmera ou a galeria. */
export function estaNoCelular(): boolean {
  return typeof window !== "undefined" && window.matchMedia?.("(pointer: coarse)").matches === true;
}

/** Troca dois itens de lugar (ordem das páginas); fora do intervalo, devolve a lista igual. */
export function trocarDeLugar<T>(lista: T[], i: number, j: number): T[] {
  const a = lista[i];
  const b = lista[j];
  if (a === undefined || b === undefined) return lista;
  const copia = [...lista];
  copia[i] = b;
  copia[j] = a;
  return copia;
}
