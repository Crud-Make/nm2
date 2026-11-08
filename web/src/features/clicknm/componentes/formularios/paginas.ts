import type { Pergunta } from "../../api/formularios";

// o contrato aceita as páginas 0 a 9; na tela, "Página 1" a "Página 10"
export const PAGINAS = Array.from({ length: 10 }, (_, i) => i);

// as perguntas ficam em ordem de página: o mostrarSe "de uma pergunta anterior" vale também entre páginas
export const emOrdem = (perguntas: readonly Pergunta[]) =>
  perguntas.toSorted((a, b) => a.pagina - b.pagina);

export const ultimaPagina = (perguntas: readonly Pergunta[]) =>
  Math.max(0, ...perguntas.map((p) => p.pagina));

export interface GrupoDaPagina {
  pagina: number;
  itens: { pergunta: Pergunta; indice: number }[];
}

// as perguntas (já em ordem) agrupadas por página, com o índice no formulário inteiro
export function porPagina(perguntas: readonly Pergunta[]): GrupoDaPagina[] {
  const grupos: GrupoDaPagina[] = [];
  perguntas.forEach((pergunta, indice) => {
    const ultimo = grupos.at(-1);
    if (ultimo?.pagina === pergunta.pagina) ultimo.itens.push({ pergunta, indice });
    else grupos.push({ pagina: pergunta.pagina, itens: [{ pergunta, indice }] });
  });
  return grupos;
}

// subir ou descer: troca com a vizinha da mesma página; na borda, passa para a página vizinha
export function moverNaPagina(perguntas: readonly Pergunta[], i: number, passo: -1 | 1) {
  const atual = perguntas[i];
  const vizinha = perguntas[i + passo];
  if (atual === undefined || vizinha === undefined) return [...perguntas];
  if (vizinha.pagina !== atual.pagina) {
    return perguntas.map((p, j) => (j === i ? { ...p, pagina: vizinha.pagina } : p));
  }
  const novas = [...perguntas];
  novas[i] = vizinha;
  novas[i + passo] = atual;
  return novas;
}
