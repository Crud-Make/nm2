import type { Pergunta } from "../../api/formularios";

// o contrato aceita as páginas 0 a 9; na tela, "Página 1" a "Página 10"
export const PAGINAS = Array.from({ length: 10 }, (_, i) => i);

// ausente no contrato = página 0
export const paginaDe = (p: Pergunta) => p.pagina ?? 0;

// as perguntas ficam em ordem de página: o mostrarSe "de uma pergunta anterior" vale também entre páginas
export const emOrdem = (perguntas: readonly Pergunta[]) =>
  perguntas.toSorted((a, b) => paginaDe(a) - paginaDe(b));

export const ultimaPagina = (perguntas: readonly Pergunta[]) =>
  Math.max(0, ...perguntas.map(paginaDe));

export interface GrupoDaPagina {
  pagina: number;
  itens: { pergunta: Pergunta; indice: number }[];
}

// as perguntas (já em ordem) agrupadas por página, com o índice no formulário inteiro
export function porPagina(perguntas: readonly Pergunta[]): GrupoDaPagina[] {
  const grupos: GrupoDaPagina[] = [];
  perguntas.forEach((pergunta, indice) => {
    const ultimo = grupos.at(-1);
    if (ultimo?.pagina === paginaDe(pergunta)) ultimo.itens.push({ pergunta, indice });
    else grupos.push({ pagina: paginaDe(pergunta), itens: [{ pergunta, indice }] });
  });
  return grupos;
}

// subir ou descer: troca com a vizinha da mesma página; na borda, passa para a página vizinha
export function moverNaPagina(perguntas: readonly Pergunta[], i: number, passo: -1 | 1) {
  const atual = perguntas[i];
  const vizinha = perguntas[i + passo];
  if (atual === undefined || vizinha === undefined) return [...perguntas];
  if (paginaDe(vizinha) !== paginaDe(atual)) {
    return perguntas.map((p, j) => (j === i ? { ...p, pagina: paginaDe(vizinha) } : p));
  }
  const novas = [...perguntas];
  novas[i] = vizinha;
  novas[i + passo] = atual;
  return novas;
}
