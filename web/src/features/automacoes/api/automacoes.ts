import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type Automacao = components["schemas"]["Automacao"];
export type EntradaAutomacao = components["schemas"]["EntradaAutomacao"];
export type Gatilho = components["schemas"]["GatilhoAutomacao"];
export type Condicao = components["schemas"]["CondicaoAutomacao"];
export type ItemCondicao = components["schemas"]["ItemCondicaoAutomacao"];
export type Acao = components["schemas"]["AcaoAutomacao"];
export type Execucao = components["schemas"]["ExecucaoAutomacao"];
export type Resultado = Execucao["resultado"];

export function useAutomacoes() {
  return useQuery({
    queryKey: chaves.regras,
    queryFn: async () => exigir(await cliente.GET("/v1/automacoes"), "listar automações").itens,
  });
}

export interface FiltroDeExecucoes {
  regraId?: string;
  resultado?: Resultado;
}

export function useExecucoes(filtro: FiltroDeExecucoes) {
  return useInfiniteQuery({
    queryKey: chaves.execucoes(filtro),
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/automacoes/execucoes", {
          params: { query: { ...filtro, cursor: pageParam === "" ? undefined : pageParam } },
        }),
        "listar execuções",
      ),
    initialPageParam: "",
    getNextPageParam: (pagina) => pagina.proximoCursor,
  });
}

function useAtualiza<A, R>(mutationFn: (argumento: A) => Promise<R>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn,
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: chaves.regras, exact: true });
    },
  });
}

export function useCriarAutomacao() {
  return useAtualiza(async (body: EntradaAutomacao) =>
    exigir(await cliente.POST("/v1/automacoes", { body }), "criar automação"),
  );
}

export function useAlterarAutomacao(id: string) {
  return useAtualiza(async (body: EntradaAutomacao) =>
    exigir(
      await cliente.PATCH("/v1/automacoes/{id}", { params: { path: { id } }, body }),
      "alterar automação",
    ),
  );
}

export function useApagarAutomacao(id: string) {
  return useAtualiza(async () => {
    const { response } = await cliente.DELETE("/v1/automacoes/{id}", {
      params: { path: { id } },
    });
    if (!response.ok) throw new ErroDaApi(response.status, undefined, "apagar automação");
  });
}

export function useLigarOuPausar(id: string) {
  return useAtualiza(async (ligar: boolean) => {
    const params = { params: { path: { id } } };
    return ligar
      ? exigir(await cliente.POST("/v1/automacoes/{id}/ligar", params), "ligar automação")
      : exigir(await cliente.POST("/v1/automacoes/{id}/pausar", params), "pausar automação");
  });
}

export function useDuplicarAutomacao(id: string) {
  return useAtualiza(async () =>
    exigir(
      await cliente.POST("/v1/automacoes/{id}/duplicar", { params: { path: { id } } }),
      "duplicar automação",
    ),
  );
}
