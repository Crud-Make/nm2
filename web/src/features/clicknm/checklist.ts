import type { ItemChecklist } from "./api/tipos";

export interface RamoDoChecklist {
  item: ItemChecklist;
  filhos: ItemChecklist[];
}

// índice fracionário: a ordem é a comparação simples das chaves, como no servidor
function porOrdem(a: ItemChecklist, b: ItemChecklist) {
  if (a.ordem === b.ordem) return 0;
  return a.ordem < b.ordem ? -1 : 1;
}

// um nível só: item com pai fica embaixo dele; pai que não veio deixa o filho em cima
export function arvoreDoChecklist(itens: readonly ItemChecklist[]): RamoDoChecklist[] {
  const ordenados = [...itens].sort(porOrdem);
  const ids = new Set(ordenados.map((i) => i.id));
  const raiz = ordenados.filter((i) => i.paiId === undefined || !ids.has(i.paiId));
  return raiz.map((item) => ({
    item,
    filhos: ordenados.filter((i) => i.paiId === item.id),
  }));
}
