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
export type Vinculos = Esquemas["VinculosImportacao"];
export type FalhaImportacao = Esquemas["FalhaImportacao"];
export type Fase = Esquemas["ProgressoImportacao"]["fase"];
export type Motivo = NonNullable<Importacao["motivo"]>;
export type Workspace = Esquemas["WorkspaceClickUp"];
export type EspacoClickUp = Esquemas["EspacoClickUp"];
export type EstadoImportacao = Esquemas["EstadoImportacao"];
export type Previa = Esquemas["PreviaImportacao"];
export type Bloqueio = Esquemas["BloqueioImportacao"];
export type Conflito = Esquemas["ConflitoImportacao"];

// relê a cada 3 s enquanto roda (spec 055-K, front item 4)
export const INTERVALO_DA_IMPORTACAO = 3_000;

const raiz = [...chaves.raiz, "importacoes"] as const;
const chavesDaImportacao = {
  lista: raiz,
  uma: (id: string) => [...raiz, id] as const,
  bloqueios: (id: string) => [...raiz, id, "bloqueios"] as const,
  conflitos: [...raiz, "conflitos"] as const,
};

export function estaAtiva(i: Pick<Importacao, "estado"> | undefined): boolean {
  return i?.estado === "na_fila" || i?.estado === "rodando";
}

// quantas falhas passaram do limite da lista do relatório; o antigo vem sem o total
export function falhasNaoListadas(r: Relatorio | undefined): number {
  return r?.falhasTotal === undefined ? 0 : r.falhasTotal - r.falhas.length;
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

// lista do ClickUp: cada leitura gasta o limite de lá, então só relê quando a pessoa pede
const DO_CLICKUP = {
  retry: false,
  refetchOnWindowFocus: false,
  refetchOnReconnect: false,
} as const;

// versao = quando o token foi cadastrado: trocar o token relê
export function useWorkspacesDoClickUp(versao: string) {
  return useQuery({
    ...DO_CLICKUP,
    queryKey: [...raiz, "workspaces", versao],
    queryFn: async () =>
      exigir(
        await cliente.POST("/v1/clicknm/importacoes/workspaces", { body: {} }),
        "listar os workspaces do ClickUp",
      ).itens,
  });
}

export function useEspacosDoClickUp(versao: string, workspaceId: string) {
  return useQuery({
    ...DO_CLICKUP,
    queryKey: [...raiz, "espacos", versao, workspaceId],
    enabled: workspaceId !== "",
    queryFn: async () =>
      exigir(
        await cliente.POST("/v1/clicknm/importacoes/espacos", { body: { workspaceId } }),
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
  indexarNoCaco: boolean;
}

export function useCriarImportacao() {
  const guardar = useGuardar();
  return useMutation({
    mutationFn: async (nova: NovaImportacao) =>
      exigir(
        await cliente.POST("/v1/clicknm/importacoes", {
          params: { header: chaveNova() },
          body: nova,
        }),
        "criar a importação",
      ),
    onSuccess: guardar,
  });
}

interface Retomada {
  completa: boolean;
  indexarNoCaco: boolean;
}

// completa relê tudo, sem ela só o que mudou; as duas começam pela prévia (spec 102). indexarNoCaco vai sempre: vale o
// que está na tela, não o que a importação guardou (spec 100, item 7)
export function useRetomarImportacao(id: string) {
  const guardar = useGuardar();
  return useMutation({
    mutationFn: async (body: Retomada) =>
      exigir(
        await cliente.POST("/v1/clicknm/importacoes/{id}/retomar", {
          params: { path: { id } },
          body,
        }),
        "retomar a importação",
      ),
    onSuccess: guardar,
  });
}

// a prévia foi aceita: só daqui em diante o NM grava
export function useConfirmarImportacao(id: string) {
  const queryClient = useQueryClient();
  const guardar = useGuardar();
  return useMutation({
    mutationFn: async (indexarNoCaco: boolean) =>
      exigir(
        await cliente.POST("/v1/clicknm/importacoes/{id}/confirmar", {
          params: { path: { id } },
          body: { indexarNoCaco },
        }),
        "confirmar a importação",
      ),
    onSuccess: guardar,
    // 409: ela mudou de estado noutra tela
    onError: () =>
      queryClient.invalidateQueries({ queryKey: chavesDaImportacao.uma(id), exact: true }),
  });
}

export function useBloqueios(id: string) {
  return useQuery({
    queryKey: chavesDaImportacao.bloqueios(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clicknm/importacoes/{id}/bloqueios", { params: { path: { id } } }),
        "listar o que ficou de fora",
      ),
  });
}

export function useConflitos() {
  return useQuery({
    queryKey: chavesDaImportacao.conflitos,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/clicknm/importacoes/conflitos"), "listar os conflitos"),
  });
}

export function useResolverConflito() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) =>
      semCorpo(
        await cliente.POST("/v1/clicknm/importacoes/conflitos/{id}/resolver", {
          params: { path: { id } },
        }),
        "resolver o conflito",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chavesDaImportacao.conflitos }),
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

// parou (prévia pronta, concluída ou falhou): a lista relê para não mostrar "rodando"
export function useRelerImportacoes() {
  const queryClient = useQueryClient();
  return useCallback(
    () => queryClient.invalidateQueries({ queryKey: chavesDaImportacao.lista, exact: true }),
    [queryClient],
  );
}
