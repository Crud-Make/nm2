import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

import { chaves } from "./chaves";

export type DestinoWebhook = components["schemas"]["DestinoWebhook"];
export type EventoWebhook = components["schemas"]["EventoWebhook"];
export type EntregaWebhook = components["schemas"]["EntregaWebhook"];
export type NovoDestino =
  paths["/v1/destinos-webhook"]["post"]["requestBody"]["content"]["application/json"];
export type MudancaDoDestino =
  paths["/v1/destinos-webhook/{id}"]["patch"]["requestBody"]["content"]["application/json"];

export function useDestinos() {
  return useQuery({
    queryKey: chaves.destinos,
    queryFn: async () => exigir(await cliente.GET("/v1/destinos-webhook"), "listar destinos").itens,
  });
}

export function useEntregas(id: string) {
  return useInfiniteQuery({
    queryKey: chaves.entregas(id),
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/destinos-webhook/{id}/entregas", {
          params: { path: { id }, query: { cursor: pageParam === "" ? undefined : pageParam } },
        }),
        "listar entregas",
      ),
    initialPageParam: "",
    getNextPageParam: (pagina) => pagina.proximoCursor,
  });
}

function useAtualiza<A, R>(mutationFn: (argumento: A) => Promise<R>, entregasDe?: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn,
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: chaves.destinos, exact: true });
      if (entregasDe !== undefined) {
        await queryClient.invalidateQueries({ queryKey: chaves.entregas(entregasDe) });
      }
    },
  });
}

export function useCriarDestino() {
  return useAtualiza(async (body: NovoDestino) =>
    exigir(await cliente.POST("/v1/destinos-webhook", { body }), "criar destino"),
  );
}

export function useAlterarDestino(id: string) {
  return useAtualiza(async (body: MudancaDoDestino) =>
    exigir(
      await cliente.PATCH("/v1/destinos-webhook/{id}", { params: { path: { id } }, body }),
      "alterar destino",
    ),
  );
}

export function useApagarDestino(id: string) {
  return useAtualiza(async () => {
    const { response } = await cliente.DELETE("/v1/destinos-webhook/{id}", {
      params: { path: { id } },
    });
    if (!response.ok) throw new ErroDaApi(response.status, undefined, "apagar destino");
  });
}

export function useTrocarSegredo(id: string) {
  return useAtualiza(
    async () =>
      exigir(
        await cliente.POST("/v1/destinos-webhook/{id}/segredo", { params: { path: { id } } }),
        "trocar segredo",
      ).segredo,
  );
}

// o teste vira uma entrega no histórico
export function useTestarDestino(id: string) {
  return useAtualiza(
    async () =>
      exigir(
        await cliente.POST("/v1/destinos-webhook/{id}/testar", { params: { path: { id } } }),
        "testar destino",
      ),
    id,
  );
}

export function useReenviarEntrega(destinoId: string) {
  return useAtualiza(
    async (id: string) =>
      exigir(
        await cliente.POST("/v1/entregas-webhook/{id}/reenviar", { params: { path: { id } } }),
        "reenviar entrega",
      ),
    destinoId,
  );
}
