import { useInfiniteQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import type { Tarefa } from "./abas";

// todas as tarefas do cliente, com ou sem prazo, 50 por página até acabar (spec 096, "O que a pessoa vê")
export function useTodasAsTarefasDaPasta(pastaId: string) {
  return useInfiniteQuery({
    queryKey: ["controladoria", "tarefas", pastaId, "todas"],
    initialPageParam: 1,
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/tarefas", {
          params: { query: { clienteId: pastaId, pagina: pageParam } },
        }),
        "listar tarefas",
      ),
    getNextPageParam: (ultima, paginas, ultimaPagina) => {
      const lidas = paginas.reduce((n, p) => n + p.itens.length, 0);
      return ultima.itens.length > 0 && lidas < ultima.total
        ? ultimaPagina + 1
        : undefined;
    },
  });
}

export interface TarefaComFilhas {
  tarefa: Tarefa;
  filhas: Tarefa[];
}

// a subtarefa fica sob a pai quando a pai veio na lista; sem a pai, fica solta
export function agruparPorPai(tarefas: Tarefa[]): TarefaComFilhas[] {
  const ids = new Set(tarefas.map((t) => t.id));
  const filhas = new Map<string, Tarefa[]>();
  for (const t of tarefas) {
    if (t.tarefaPaiId === undefined || !ids.has(t.tarefaPaiId)) continue;
    filhas.set(t.tarefaPaiId, [...(filhas.get(t.tarefaPaiId) ?? []), t]);
  }
  return tarefas
    .filter((t) => t.tarefaPaiId === undefined || !ids.has(t.tarefaPaiId))
    .map((t) => ({ tarefa: t, filhas: filhas.get(t.id) ?? [] }));
}
