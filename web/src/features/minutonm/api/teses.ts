import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { detalheDe, ErroComDetalhe, exigirComDetalhe } from "./problema";

export type TeseMinuta = components["schemas"]["TeseMinuta"];
export type TeseMinutaEntrada = components["schemas"]["TeseMinutaEntrada"];

// banco de teses do escritório (spec 066-B); q com palavras, as mais aderentes primeiro
export function useTeses(area = "", q = "") {
  return useQuery({
    queryKey: chaves.teses(area, q),
    queryFn: async () =>
      exigirComDetalhe(
        await cliente.GET("/v1/teses-minuta", {
          params: {
            query: { area: area || undefined, q: q.trim() || undefined },
          },
        }),
        "listar teses",
      ).itens,
  });
}

// áreas ligadas da lista area_direito do escritório
export function useAreasDaTese() {
  return useQuery({
    queryKey: chaves.areas,
    queryFn: async () =>
      exigirComDetalhe(
        await cliente.GET("/v1/listas/{tipo}", {
          params: { path: { tipo: "area_direito" } },
        }),
        "ler áreas",
      ).filter((o) => o.ativa),
  });
}

function useInvalidarTeses() {
  const queryClient = useQueryClient();
  return () =>
    queryClient.invalidateQueries({ queryKey: ["minutonm", "teses"] });
}

export function useSalvarTese() {
  const invalidar = useInvalidarTeses();
  return useMutation({
    mutationFn: async (p: { id?: string; entrada: TeseMinutaEntrada }) => {
      if (p.id === undefined) {
        return exigirComDetalhe(
          await cliente.POST("/v1/teses-minuta", { body: p.entrada }),
          "criar tese",
        );
      }
      return exigirComDetalhe(
        await cliente.PUT("/v1/teses-minuta/{id}", {
          params: { path: { id: p.id } },
          body: p.entrada,
        }),
        "editar tese",
      );
    },
    onSettled: invalidar,
  });
}

export function useApagarTese() {
  const invalidar = useInvalidarTeses();
  return useMutation({
    mutationFn: async (id: string) => {
      const { error, response } = await cliente.DELETE(
        "/v1/teses-minuta/{id}",
        {
          params: { path: { id } },
        },
      );
      if (!response.ok)
        throw new ErroComDetalhe(
          response.status,
          detalheDe(error),
          "apagar tese",
        );
    },
    onSettled: invalidar,
  });
}
