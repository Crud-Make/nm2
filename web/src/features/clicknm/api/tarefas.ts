import { keepPreviousData, useQuery } from "@tanstack/react-query";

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
