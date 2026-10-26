import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

import { chaves } from "./chaves";

export type Lote = components["schemas"]["Lote"];
export type PedidoDeLote = paths["/v1/lotes"]["post"]["requestBody"]["content"]["application/json"];
type Busca = paths["/v1/contatos"]["get"]["responses"]["200"]["content"]["application/json"];
export type ContatoAchado = Busca["itens"][number];

// enquanto alguma minuta do lote gera, relê
export function useLote(id: string) {
  return useQuery({
    queryKey: chaves.lote(id),
    queryFn: async () =>
      exigir(await cliente.GET("/v1/lotes/{id}", { params: { path: { id } } }), "ler lote"),
    refetchInterval: (consulta) =>
      consulta.state.data?.minutas.some((m) => m.estado === "gerando") === true ? 4000 : false,
  });
}

export function usePedirLote() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: PedidoDeLote) =>
      exigir(await cliente.POST("/v1/lotes", { body }), "pedir lote"),
    onSuccess: (lote) => queryClient.setQueryData(chaves.lote(lote.id), lote),
  });
}

export function useAprovarMolde(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.POST("/v1/lotes/{id}/aprovar-molde", { params: { path: { id } } }),
        "aprovar molde",
      ),
    onSuccess: (lote) => queryClient.setQueryData(chaves.lote(id), lote),
  });
}

// a busca só parte com 2 letras ou mais
export function useBuscarContatos(busca: string) {
  const termo = busca.trim();
  return useQuery({
    queryKey: chaves.contatos(termo),
    enabled: termo.length >= 2,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/contatos", { params: { query: { busca: termo } } }),
        "buscar contatos",
      ).itens,
  });
}
