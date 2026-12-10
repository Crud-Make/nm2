// a mesma regra do servidor (spec 012, item 9): pontas aparadas, 1 a 40 caracteres, até 20, repetida entra uma vez
export const MAXIMO_DE_ETIQUETAS = 20;
export const MAXIMO_DA_ETIQUETA = 40;

const chave = (etiqueta: string) => etiqueta.toLowerCase();

function tamanho(texto: string): number {
  return [...texto].length;
}

export function etiquetaValida(texto: string): boolean {
  const aparada = texto.trim();
  return tamanho(aparada) >= 1 && tamanho(aparada) <= MAXIMO_DA_ETIQUETA;
}

// apara, descarta as inválidas e tira as repetidas ignorando maiúsculas, mantendo a primeira grafia
export function normalizarEtiquetas(lista: readonly string[]): string[] {
  const vistas = new Set<string>();
  const resultado: string[] = [];
  for (const texto of lista) {
    const etiqueta = texto.trim();
    if (!etiquetaValida(etiqueta) || vistas.has(chave(etiqueta))) continue;
    vistas.add(chave(etiqueta));
    resultado.push(etiqueta);
  }
  return resultado;
}

export function temEtiqueta(
  lista: readonly string[],
  etiqueta: string,
): boolean {
  return lista.some((atual) => chave(atual) === chave(etiqueta.trim()));
}

export type ResultadoDaEtiqueta = { etiquetas: string[] } | { erro: string };

export function porEtiqueta(
  atuais: readonly string[],
  texto: string,
): ResultadoDaEtiqueta {
  const etiqueta = texto.trim();
  if (etiqueta === "") return { erro: "Escreva a etiqueta." };
  if (tamanho(etiqueta) > MAXIMO_DA_ETIQUETA) {
    return { erro: `A etiqueta tem até ${MAXIMO_DA_ETIQUETA} caracteres.` };
  }
  if (temEtiqueta(atuais, etiqueta)) return { etiquetas: [...atuais] };
  if (atuais.length >= MAXIMO_DE_ETIQUETAS) {
    return { erro: `A conversa tem até ${MAXIMO_DE_ETIQUETAS} etiquetas.` };
  }
  return { etiquetas: [...atuais, etiqueta] };
}

export function tirarEtiqueta(
  atuais: readonly string[],
  etiqueta: string,
): string[] {
  return atuais.filter((atual) => atual !== etiqueta);
}
