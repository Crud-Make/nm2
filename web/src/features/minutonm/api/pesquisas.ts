import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type PesquisaProfunda = components["schemas"]["PesquisaProfunda"];

const INTERVALO_PESQUISANDO_MS = 3000;

export const emAndamento = (p: PesquisaProfunda) =>
  p.estado !== "concluida" && p.estado !== "falhou";

// as pesquisas de quem pede; relê sozinha enquanto alguma roda
export function usePesquisas() {
  return useQuery({
    queryKey: chaves.pesquisas,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/pesquisas-profundas"), "listar pesquisas").itens,
    refetchInterval: (consulta) =>
      consulta.state.data?.some(emAndamento) === true ? INTERVALO_PESQUISANDO_MS : false,
  });
}

export function usePedirPesquisa() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: { pergunta: string; sigilosa: boolean; chaveIdempotencia: string }) =>
      exigir(await cliente.POST("/v1/pesquisas-profundas", { body }), "pedir pesquisa"),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.pesquisas }),
  });
}

export function useRevisarRelatorio() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, relatorio }: { id: string; relatorio: string }) =>
      exigir(
        await cliente.PUT("/v1/pesquisas-profundas/{id}/relatorio", {
          params: { path: { id } },
          body: { relatorio },
        }),
        "salvar relatório",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.pesquisas }),
  });
}
