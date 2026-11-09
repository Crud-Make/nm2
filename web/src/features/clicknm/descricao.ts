import type { Bloco } from "./api/tipos";

export type TipoDeBloco = Bloco["tipo"];

export const ROTULO_DO_BLOCO: Record<TipoDeBloco, string> = {
  paragrafo: "Parágrafo",
  titulo: "Título",
  lista: "Lista",
  lista_numerada: "Lista numerada",
  citacao: "Citação",
  codigo: "Código",
};

// limites do contrato (DescricaoRica)
const MAX_BLOCOS = 500;
const MAX_POR_BLOCO = 10_000;
const MAX_TOTAL = 100_000;

export function novoBloco(tipo: TipoDeBloco = "paragrafo"): Bloco {
  return { id: crypto.randomUUID(), tipo, texto: "" };
}

export function mudarBloco(blocos: readonly Bloco[], id: string, parte: Partial<Bloco>): Bloco[] {
  return blocos.map((b) => (b.id === id ? { ...b, ...parte } : b));
}

export function blocoDepois(blocos: readonly Bloco[], id: string, novo: Bloco): Bloco[] {
  const indice = blocos.findIndex((b) => b.id === id);
  if (indice < 0) return [...blocos, novo];
  return [...blocos.slice(0, indice + 1), novo, ...blocos.slice(indice + 1)];
}

// o que vai para o servidor: sem bloco vazio
export function blocosParaGravar(blocos: readonly Bloco[]): Bloco[] {
  return blocos.filter((b) => b.texto.trim() !== "");
}

export function problemaDaDescricao(blocos: readonly Bloco[]): string | undefined {
  if (blocos.length > MAX_BLOCOS) return `A descrição passa de ${MAX_BLOCOS} blocos.`;
  if (blocos.some((b) => b.texto.length > MAX_POR_BLOCO))
    return "Um bloco passa de 10 mil caracteres; divida em dois.";
  const total = blocos.reduce((soma, b) => soma + b.texto.length, 0);
  if (total > MAX_TOTAL) return "A descrição passa de 100 mil caracteres.";
  return undefined;
}
