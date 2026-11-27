import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type IdentidadeEscritorio = components["schemas"]["IdentidadeEscritorio"];
export type VersaoIdentidade = components["schemas"]["VersaoIdentidade"];

export const IDENTIDADE_MIN = 10;
export const IDENTIDADE_MAX = 20000;

const chave = ["identidade-escritorio"] as const;

export function useIdentidade() {
  return useQuery({
    queryKey: chave,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/identidade-escritorio"), "ler a identidade do escritório"),
  });
}

// publicar e restaurar devolvem a identidade inteira: troca no cache sem reler
export function usePublicarIdentidade() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (texto: string) =>
      exigir(
        await cliente.PUT("/v1/identidade-escritorio", { body: { texto } }),
        "publicar a identidade do escritório",
      ),
    onSuccess: (nova) => queryClient.setQueryData(chave, nova),
  });
}

export function useRestaurarIdentidade() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (versao: number) =>
      exigir(
        await cliente.POST("/v1/identidade-escritorio/versoes/{versao}/restaurar", {
          params: { path: { versao } },
        }),
        "restaurar a identidade do escritório",
      ),
    onSuccess: (nova) => queryClient.setQueryData(chave, nova),
  });
}
