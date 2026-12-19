import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { exigirComDetalhe } from "./problema";

export type Revisao = components["schemas"]["Revisao"];
export type Apontamento = Revisao["apontamentos"][number];

const INTERVALO_REVISANDO_MS = 4000;

// enquanto alguma peça estiver em revisão, a lista relê sozinha
export function useRevisoes() {
  return useQuery({
    queryKey: chaves.revisoes,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/revisoes"), "listar revisões").itens,
    refetchInterval: (consulta) =>
      consulta.state.data?.some((r) => r.estado === "revisando") === true
        ? INTERVALO_REVISANDO_MS
        : false,
  });
}

export function usePedirRevisao() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ arquivo, chave }: { arquivo: File; chave: string }) =>
      exigirComDetalhe(
        await cliente.POST("/v1/revisoes", {
          body: { arquivo, chaveIdempotencia: chave },
          bodySerializer: () => {
            const dados = new FormData();
            dados.append("arquivo", arquivo);
            dados.append("chaveIdempotencia", chave);
            return dados;
          },
        }),
        "pedir revisão",
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.revisoes }),
  });
}

export function useTentarRevisaoDeNovo() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/revisoes/{id}/tentar-de-novo", {
          params: { path: { id } },
        }),
        "tentar a revisão de novo",
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.revisoes }),
  });
}
