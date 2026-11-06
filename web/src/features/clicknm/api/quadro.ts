import { useMutation, useQueries, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";
import type { Prioridade } from "./tipos";
import { consultarTarefas, type ConfigVisualizacao, type DonoVisualizacao } from "./visualizacoes";

// arrastar entre colunas de prioridade é o PATCH da tarefa (spec 055, item 31)
export function useMudarPrioridade() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ tarefaId, prioridade }: { tarefaId: string; prioridade: Prioridade }) =>
      exigir(
        await cliente.PATCH("/v1/tarefas/{id}", {
          params: { path: { id: tarefaId } },
          body: { prioridade },
        }),
        "mudar a prioridade da tarefa",
      ),
    onSettled: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}

// "carregar mais" do quadro: por grupo, as páginas pedidas (200 cada) no lugar das 50 da consulta
export function usePaginasDosGrupos(
  dono: DonoVisualizacao,
  config: ConfigVisualizacao,
  pedidas: Readonly<Record<string, number>>,
) {
  const pares = Object.entries(pedidas).flatMap(([grupo, paginas]) =>
    Array.from({ length: paginas }, (_, i) => ({ grupo, pagina: i + 1 })),
  );
  return useQueries({
    queries: pares.map(({ grupo, pagina }) => ({
      queryKey: [...chaves.consulta(dono, config), "grupo", grupo, pagina],
      queryFn: () => consultarTarefas(dono, config, grupo, pagina),
    })),
    combine: (resultados) => ({
      carregando: resultados.some((r) => r.isFetching),
      erros: pares.filter((_, i) => resultados[i]?.isError).map((p) => p.grupo),
      grupos: resultados.flatMap((r) => r.data?.grupos ?? []),
    }),
  });
}
