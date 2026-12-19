import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type Estilo = components["schemas"]["Estilo"];

// a extração das peças roda em segundo plano: relê enquanto alguma estiver extraindo
export function useEstilo() {
  return useQuery({
    queryKey: chaves.estilo,
    queryFn: async () => exigir(await cliente.GET("/v1/estilo"), "ler estilo"),
    refetchInterval: (consulta) =>
      consulta.state.data?.pecas.some((p) => p.estado === "extraindo") === true
        ? 4000
        : false,
  });
}

export function useEnviarPeca() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (arquivo: File) =>
      exigir(
        await cliente.POST("/v1/estilo", {
          body: { arquivo },
          bodySerializer: (corpo) => {
            const dados = new FormData();
            dados.append("arquivo", corpo.arquivo);
            return dados;
          },
        }),
        "enviar peça",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.estilo }),
  });
}

export function useTirarPeca() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/estilo/{id}", {
        params: { path: { id } },
      });
      if (!response.ok)
        throw new ErroDaApi(response.status, undefined, "tirar peça");
    },
    // a peça tirada sai também dos perfis que a usavam
    onSuccess: () =>
      Promise.all(
        [chaves.estilo, chaves.perfis].map((queryKey) =>
          queryClient.invalidateQueries({ queryKey }),
        ),
      ),
  });
}
