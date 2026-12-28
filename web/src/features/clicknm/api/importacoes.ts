import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useCallback } from "react";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { chaveNova, semCorpo } from "./comum";

type Esquemas = components["schemas"];
export type Importacao = Esquemas["Importacao"];
export type Relatorio = Esquemas["RelatorioImportacao"];
export type Fase = Esquemas["ProgressoImportacao"]["fase"];
export type Motivo = NonNullable<Importacao["motivo"]>;
export type EspacoClickUp = Esquemas["EspacoClickUp"];
export type EstadoImportacao = Esquemas["EstadoImportacao"];

// relê a cada 3 s enquanto roda (spec 055-K, front item 4)
export const INTERVALO_DA_IMPORTACAO = 3_000;

const raiz = [...chaves.raiz, "importacoes"] as const;
const chavesDaImportacao = {
  lista: raiz,
  uma: (id: string) => [...raiz, id] as const,
};

export function estaAtiva(i: Pick<Importacao, "estado"> | undefined): boolean {
  return i?.estado === "na_fila" || i?.estado === "rodando";
}

export function useImportacoes() {
  return useQuery({
    queryKey: chavesDaImportacao.lista,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/clicknm/importacoes"), "listar importações").itens,
  });
}

export function useImportacao(id: string) {
  return useQuery({
    queryKey: chavesDaImportacao.uma(id),
    refetchInterval: (q) => (estaAtiva(q.state.data) ? INTERVALO_DA_IMPORTACAO : false),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clicknm/importacoes/{id}", { params: { path: { id } } }),
        "ver a importação",
      ),
  });
}

// o token entra pelo fecho, não pelas variáveis: o cache de mutações do TanStack é global
export function useConferirToken(token: string) {
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.POST("/v1/clicknm/importacoes/workspaces", { body: { token } }),
        "conferir o token",
      ).itens,
  });
}

// mutação, e não consulta: o token não pode virar chave de cache
export function useEspacosDoClickUp(token: string) {
  return useMutation({
    mutationFn: async (workspaceId: string) =>
      exigir(
        await cliente.POST("/v1/clicknm/importacoes/espacos", { body: { token, workspaceId } }),
        "listar os espaços do ClickUp",
      ).itens,
  });
}

function useGuardar() {
  const queryClient = useQueryClient();
  return (i: Importacao) => {
    queryClient.setQueryData(chavesDaImportacao.uma(i.id), i);
    return queryClient.invalidateQueries({ queryKey: chavesDaImportacao.lista, exact: true });
  };
}

interface NovaImportacao {
  workspaceId: string;
  espacoIds: string[];
}

export function useCriarImportacao(token: string) {
  const guardar = useGuardar();
  return useMutation({
    mutationFn: async (nova: NovaImportacao) =>
      exigir(
        await cliente.POST("/v1/clicknm/importacoes", {
          params: { header: chaveNova() },
          body: { token, ...nova },
        }),
        "criar a importação",
      ),
    onSuccess: guardar,
  });
}

// token vazio = usa o guardado; completa relê tudo, sem ela só o que mudou (spec 102)
export function useRetomarImportacao(id: string, token: string) {
  const guardar = useGuardar();
  return useMutation({
    mutationFn: async (completa: boolean) =>
      exigir(
        await cliente.POST("/v1/clicknm/importacoes/{id}/retomar", {
          params: { path: { id } },
          body: { ...(token !== "" && { token }), ...(completa && { completa }) },
        }),
        "retomar a importação",
      ),
    onSuccess: guardar,
  });
}

export function useApagarToken(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      semCorpo(
        await cliente.DELETE("/v1/clicknm/importacoes/{id}/token", { params: { path: { id } } }),
        "apagar o token",
      ),
    onSettled: () => queryClient.invalidateQueries({ queryKey: raiz }),
  });
}

// a importação concluída criou espaços: a árvore relê
export function useRelerArvore() {
  const queryClient = useQueryClient();
  return useCallback(
    () => queryClient.invalidateQueries({ queryKey: chaves.arvore }),
    [queryClient],
  );
}

// terminou (concluída ou falhou): a lista das importações relê para não mostrar "rodando"
export function useRelerImportacoes() {
  const queryClient = useQueryClient();
  return useCallback(
    () => queryClient.invalidateQueries({ queryKey: chavesDaImportacao.lista, exact: true }),
    [queryClient],
  );
}
