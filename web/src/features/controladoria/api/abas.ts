import { useQueries, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Minuta = components["schemas"]["Minuta"];
export type Honorario = components["schemas"]["Honorario"];
export type Tarefa = components["schemas"]["Tarefa"];

// a minuta é do contato: a pasta junta as dos contatos ligados (031-E, cenário 38)
export function useMinutasDaPasta(contatoIds: string[]) {
  return useQueries({
    queries: contatoIds.map((contatoId) => ({
      queryKey: ["controladoria", "minutas", contatoId],
      queryFn: async () =>
        exigir(
          await cliente.GET("/v1/minutas", {
            params: { query: { contatoId } },
          }),
          "listar minutas",
        ).itens,
    })),
    combine: (rs) => ({
      dados: rs
        .flatMap((r) => r.data ?? [])
        .sort((a, b) => b.atualizadaEm.localeCompare(a.atualizadaEm)),
      carregando: rs.some((r) => r.isPending),
      erro: rs.some((r) => r.isError),
      tentar: () => rs.forEach((r) => void r.refetch()),
    }),
  });
}

// filtro cliente= no servidor (spec 038, itens 5 e 6)
export function useHonorariosDaPasta(pastaId: string) {
  return useQuery({
    queryKey: ["controladoria", "honorarios", pastaId],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/honorarios", {
          params: { query: { cliente: pastaId } },
        }),
        "listar honorários",
      ),
  });
}

// fatais primeiro e depois por prazo (spec 045, cenário 3)
export function useTarefasDaPasta(pastaId: string) {
  return useQuery({
    queryKey: ["controladoria", "tarefas", pastaId],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/tarefas", {
          params: { query: { clienteId: pastaId } },
        }),
        "listar tarefas",
      ).itens,
  });
}
