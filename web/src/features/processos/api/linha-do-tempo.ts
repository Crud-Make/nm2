import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import { chaves } from "./processos";

type NovaMovimentacao =
  paths["/v1/processos/{id}/movimentacoes"]["post"]["requestBody"]["content"]["application/json"];
type CorrecaoDaLeitura =
  paths["/v1/movimentacoes/{id}/leitura"]["put"]["requestBody"]["content"]["application/json"];
type NovoPrazo =
  paths["/v1/movimentacoes/{id}/prazo"]["put"]["requestBody"]["content"]["application/json"];

// tudo aqui muda a ficha e a lista (última movimentação, próximo prazo): relê as duas
function useRelerProcessos() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.raiz });
}

export function useLancarMovimentacao(processoId: string) {
  const reler = useRelerProcessos();
  return useMutation({
    mutationFn: async (nova: NovaMovimentacao) =>
      exigir(
        await cliente.POST("/v1/processos/{id}/movimentacoes", {
          params: { path: { id: processoId } },
          body: nova,
        }),
        "lançar movimentação",
      ),
    onSuccess: reler,
  });
}

export function useCorrigirLeitura(movimentacaoId: string) {
  const reler = useRelerProcessos();
  return useMutation({
    mutationFn: async (correcao: CorrecaoDaLeitura) =>
      exigir(
        await cliente.PUT("/v1/movimentacoes/{id}/leitura", {
          params: { path: { id: movimentacaoId } },
          body: correcao,
        }),
        "corrigir leitura",
      ),
    onSuccess: reler,
  });
}

export function useDefinirPrazo(movimentacaoId: string) {
  const reler = useRelerProcessos();
  return useMutation({
    mutationFn: async (prazo: NovoPrazo) =>
      exigir(
        await cliente.PUT("/v1/movimentacoes/{id}/prazo", {
          params: { path: { id: movimentacaoId } },
          body: prazo,
        }),
        "definir prazo",
      ),
    onSuccess: reler,
  });
}

export function useCumprirPrazo(prazoId: string) {
  const reler = useRelerProcessos();
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.POST("/v1/prazos/{id}/cumprir", { params: { path: { id: prazoId } } }),
        "cumprir prazo",
      ),
    onSuccess: reler,
  });
}
