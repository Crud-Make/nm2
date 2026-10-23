import { keepPreviousData, useInfiniteQuery, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import type { FiltrosDaCaixa } from "../busca";
import { chaves, INTERVALO_DE_ATUALIZACAO } from "./chaves";

async function buscarPagina({ aba, canal, naoLidas }: FiltrosDaCaixa, cursor: string) {
  const query = {
    aba,
    canal,
    naoLidas: naoLidas === 1 ? true : undefined,
    cursor: cursor === "" ? undefined : cursor,
  };
  return exigir(await cliente.GET("/v1/conversas", { params: { query } }), "listar conversas");
}

export function useConversas(filtros: FiltrosDaCaixa) {
  return useInfiniteQuery({
    queryKey: chaves.lista(filtros),
    queryFn: ({ pageParam }) => buscarPagina(filtros, pageParam),
    initialPageParam: "",
    getNextPageParam: (pagina) => pagina.proximoCursor,
    placeholderData: keepPreviousData,
    refetchInterval: INTERVALO_DE_ATUALIZACAO,
  });
}

async function buscarConversa(id: string) {
  const resultado = await cliente.GET("/v1/conversas/{id}", { params: { path: { id } } });
  return exigir(resultado, "ver conversa");
}

export function useConversa(id: string) {
  return useQuery({
    queryKey: chaves.conversa(id),
    queryFn: () => buscarConversa(id),
    refetchInterval: INTERVALO_DE_ATUALIZACAO,
  });
}
