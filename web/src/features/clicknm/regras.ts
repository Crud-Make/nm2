import type { Grupo, Posicao, Status, TarefaNaLista } from "./api/tipos";

export const GRUPOS: readonly Grupo[] = ["nao_iniciado", "ativo", "fechado"];

export const ROTULO_DO_GRUPO: Record<Grupo, string> = {
  nao_iniciado: "Não iniciado",
  ativo: "Ativo",
  fechado: "Fechado",
};

export function ordenarStatus<T extends Pick<Status, "grupo" | "ordem">>(itens: readonly T[]): T[] {
  return [...itens].sort(
    (a, b) => GRUPOS.indexOf(a.grupo) - GRUPOS.indexOf(b.grupo) || a.ordem - b.ordem,
  );
}

export interface GrupoDaLista {
  status: Status;
  tarefas: TarefaNaLista[];
}

// um bloco por status em vigor, na ordem dos grupos; status sem tarefa fica de fora
export function agruparTarefas(status: readonly Status[], tarefas: readonly TarefaNaLista[]) {
  return ordenarStatus(status)
    .map((s): GrupoDaLista => ({ status: s, tarefas: tarefas.filter((t) => t.statusId === s.id) }))
    .filter((g) => g.tarefas.length > 0);
}

// soltar em cima de um item põe o arrastado antes dele (índice fracionário: só o vizinho anterior conta)
export function posicaoAoSoltar(ids: readonly string[], movidoId: string, alvoId: string) {
  if (movidoId === alvoId) return undefined;
  const semMovido = ids.filter((id) => id !== movidoId);
  const indice = semMovido.indexOf(alvoId);
  if (indice < 0) return undefined;
  const anterior = semMovido[indice - 1];
  const posicao: Posicao = anterior === undefined ? {} : { depoisDeId: anterior };
  const ordem = [...semMovido.slice(0, indice), movidoId, ...semMovido.slice(indice)];
  return { posicao, ordem };
}

export function moverNaOrdem<T>(itens: readonly T[], de: number, para: number): T[] {
  const copia = [...itens];
  const [movido] = copia.splice(de, 1);
  if (movido === undefined) return copia;
  copia.splice(para, 0, movido);
  return copia;
}
