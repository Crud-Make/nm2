import { keepPreviousData, queryOptions, useInfiniteQuery, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { Canal } from "@/api/tipos";

import type { FiltrosDaCaixa } from "../busca";
import { chaves, INTERVALO_DE_ATUALIZACAO } from "./chaves";

// os filtros comuns à lista e à contagem; marcador ligado vai como true, desligado não vai
function filtrosDaQuery({ canal, naoLidas, tipo, parada, busca }: FiltrosDaCaixa) {
  return {
    canal,
    tipo,
    busca,
    naoLidas: naoLidas === 1 ? true : undefined,
    parada: parada === 1 ? true : undefined,
  };
}

async function buscarPagina(filtros: FiltrosDaCaixa, cursor: string) {
  const query = {
    aba: filtros.aba,
    ...filtrosDaQuery(filtros),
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

// o número de cada aba usa os mesmos filtros da lista (spec 010, cenário 8)
async function contar(filtros: FiltrosDaCaixa) {
  const query = filtrosDaQuery(filtros);
  return exigir(
    await cliente.GET("/v1/conversas/contagem", { params: { query } }),
    "contar conversas",
  );
}

export function useContagem(filtros: FiltrosDaCaixa) {
  return useQuery({
    queryKey: chaves.contagem(filtros),
    queryFn: () => contar(filtros),
    placeholderData: keepPreviousData,
    refetchInterval: INTERVALO_DE_ATUALIZACAO,
  });
}

async function buscarConversa(id: string) {
  const resultado = await cliente.GET("/v1/conversas/{id}", { params: { path: { id } } });
  return exigir(resultado, "ver conversa");
}

function opcoesDaConversa(id: string) {
  return queryOptions({
    queryKey: chaves.conversa(id),
    queryFn: () => buscarConversa(id),
    refetchInterval: INTERVALO_DE_ATUALIZACAO,
  });
}

export function useConversa(id: string) {
  return useQuery(opcoesDaConversa(id));
}

// a tela inteira usa as cores do filtro de canal escolhido; com "Todos", as da conversa aberta (spec 003)
export function useCanalDaTela({ conversa, canal }: { conversa?: string; canal?: Canal }) {
  const aberta = useQuery({
    ...opcoesDaConversa(conversa ?? ""),
    enabled: conversa !== undefined,
    select: (dados) => dados.canal,
  });
  return canal ?? aberta.data;
}
