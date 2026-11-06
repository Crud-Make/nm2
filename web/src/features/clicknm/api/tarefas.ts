import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";

export interface FiltroDaLista {
  incluirFechadas: boolean;
  pagina: number;
}

async function lerTarefas(listaId: string, filtro: FiltroDaLista) {
  const r = await cliente.GET("/v1/clicknm/listas/{id}/tarefas", {
    params: { path: { id: listaId }, query: filtro },
  });
  return exigir(r, "ver as tarefas da lista");
}

export type PaginaDaLista = Awaited<ReturnType<typeof lerTarefas>>;

export function useTarefasDaLista(listaId: string, filtro: FiltroDaLista) {
  return useQuery({
    queryKey: [...chaves.tarefas(listaId), filtro],
    queryFn: () => lerTarefas(listaId, filtro),
    placeholderData: keepPreviousData,
  });
}

interface Mudanca {
  tarefaId: string;
  statusId: string;
}

async function mudarLugar({ tarefaId, statusId }: Mudanca) {
  const r = await cliente.PUT("/v1/clicknm/tarefas/{id}/lugar", {
    params: { path: { id: tarefaId }, header: { "Idempotency-Key": crypto.randomUUID() } },
    body: { statusId },
  });
  return exigir(r, "mudar o status da tarefa");
}

function trocarStatus(pagina: PaginaDaLista | undefined, { tarefaId, statusId }: Mudanca) {
  if (pagina === undefined) return pagina;
  const tarefas = pagina.tarefas.map((t) => (t.id === tarefaId ? { ...t, statusId } : t));
  return { ...pagina, tarefas };
}

// otimista: a tarefa muda de grupo na hora; no erro volta ao que era (spec 055, item 3)
export function useMudarStatusDaTarefa(listaId: string) {
  const queryClient = useQueryClient();
  const chave = chaves.tarefas(listaId);
  return useMutation({
    mutationFn: mudarLugar,
    onMutate: async (mudanca: Mudanca) => {
      await queryClient.cancelQueries({ queryKey: chave });
      const antes = queryClient.getQueriesData<PaginaDaLista>({ queryKey: chave });
      queryClient.setQueriesData<PaginaDaLista>({ queryKey: chave }, (p) =>
        trocarStatus(p, mudanca),
      );
      return { antes };
    },
    onError: (_erro, _mudanca, contexto) => {
      for (const [chaveDaPagina, pagina] of contexto?.antes ?? []) {
        queryClient.setQueryData(chaveDaPagina, pagina);
      }
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}
