import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Citacao = components["schemas"]["Citacao"];

const chaveDasCitacoes = (id: string) => ["minutas", id, "citacoes"] as const;

export function useCitacoes(id: string) {
  return useQuery({
    queryKey: chaveDasCitacoes(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/minutas/{id}/citacoes", {
          params: { path: { id } },
        }),
        "listar citações",
      ),
  });
}

// o que não achar no acervo vira [CONFERIR] numa versão nova; 409 = a versão mudou ou a minuta não está pronta
export function useConferirCitacoes(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (versaoBase: number) =>
      exigir(
        await cliente.POST("/v1/minutas/{id}/citacoes/conferir", {
          params: { path: { id } },
          body: { versaoBase },
        }),
        "conferir citações",
      ),
    onSettled: () =>
      queryClient.invalidateQueries({ queryKey: ["minutas", id] }),
  });
}
