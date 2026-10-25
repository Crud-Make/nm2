import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import { chaves } from "./chaves";

type Pagina = paths["/v1/minutas"]["get"]["responses"]["200"]["content"]["application/json"];
export type Minuta = Pagina["itens"][number];
export type PedidoDeMinuta =
  paths["/v1/minutas"]["post"]["requestBody"]["content"]["application/json"];

const INTERVALO_GERANDO_MS = 4000;

// enquanto alguma minuta estiver gerando, a lista relê sozinha
export function useMinutas(contatoId?: string) {
  return useInfiniteQuery({
    queryKey: chaves.minutas(contatoId),
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/minutas", { params: { query: { contatoId, cursor: pageParam } } }),
        "listar minutas",
      ),
    getNextPageParam: (pagina) => pagina.proximoCursor ?? undefined,
    refetchInterval: (consulta) =>
      consulta.state.data?.pages.some((p) => p.itens.some((m) => m.estado === "gerando"))
        ? INTERVALO_GERANDO_MS
        : false,
  });
}

function useInvalidarMinutas() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: ["minutonm", "minutas"] });
}

export function useGerarMinuta() {
  const invalidar = useInvalidarMinutas();
  return useMutation({
    mutationFn: async (body: PedidoDeMinuta) =>
      exigir(await cliente.POST("/v1/minutas", { body }), "gerar minuta"),
    onSuccess: invalidar,
  });
}

export function useTentarDeNovo() {
  const invalidar = useInvalidarMinutas();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/minutas/{id}/tentar-de-novo", { params: { path: { id } } }),
        "tentar de novo",
      ),
    onSuccess: invalidar,
  });
}

export function useDescartarMinuta() {
  const invalidar = useInvalidarMinutas();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/minutas/{id}/descartar", { params: { path: { id } } }),
        "descartar minuta",
      ),
    onSuccess: invalidar,
  });
}
