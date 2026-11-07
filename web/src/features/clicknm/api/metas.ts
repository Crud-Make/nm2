import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { chaveNova, semCorpo, texto, useReler, type Corpo } from "./comum";

export type PastaDeMetas = components["schemas"]["PastaMetas"];
export type Meta = components["schemas"]["Meta"];
export type AlvoDaMeta = components["schemas"]["AlvoMeta"];
export type TipoDoAlvo = components["schemas"]["TipoAlvoMeta"];
export type HistoricoDoAlvo = components["schemas"]["HistoricoAlvoMeta"];
export type NovaMeta = components["schemas"]["EntradaMeta"];
export type EdicaoDaMeta = Corpo<"/v1/clicknm/metas/{id}", "patch">;

export interface FiltroDeMetas {
  pastaId?: string;
  semPasta?: boolean;
  arquivadas?: boolean;
}

// o 422 das metas diz no detail qual campo recusou (nome, pastaId, donoIds, alvo, listaId...)
export class ErroDaMeta extends ErroDaApi {
  readonly campo: string | undefined;

  constructor(titulo: string | undefined, campo: string | undefined, op: string) {
    super(422, titulo, op);
    this.campo = campo;
  }
}

export function exigirMeta<T>(r: { data?: T; error?: unknown; response: Response }, op: string): T {
  if (r.response.status === 422) {
    throw new ErroDaMeta(texto(r.error, "title"), texto(r.error, "detail"), op);
  }
  return exigir(r, op);
}

export function usePastasDeMetas() {
  return useQuery({
    queryKey: chaves.pastasDeMetas,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/clicknm/metas/pastas"), "ver as pastas de metas").itens,
  });
}

export function useCriarPastaDeMetas() {
  return useMutation({
    mutationFn: async (nome: string) =>
      exigirMeta(
        await cliente.POST("/v1/clicknm/metas/pastas", {
          params: { header: chaveNova() },
          body: { nome },
        }),
        "criar a pasta de metas",
      ),
    onSuccess: useReler(),
  });
}

export function useRenomearPastaDeMetas() {
  return useMutation({
    mutationFn: async (p: { id: string; nome: string }) =>
      exigirMeta(
        await cliente.PATCH("/v1/clicknm/metas/pastas/{id}", {
          params: { path: { id: p.id } },
          body: { nome: p.nome },
        }),
        "renomear a pasta de metas",
      ),
    onSuccess: useReler(),
  });
}

export function useApagarPastaDeMetas() {
  return useMutation({
    mutationFn: async (id: string) =>
      semCorpo(
        await cliente.DELETE("/v1/clicknm/metas/pastas/{id}", { params: { path: { id } } }),
        "apagar a pasta de metas",
      ),
    onSuccess: useReler(),
  });
}

export function useMetas(filtro: FiltroDeMetas) {
  return useQuery({
    queryKey: chaves.metas(filtro),
    queryFn: async () =>
      exigir(await cliente.GET("/v1/clicknm/metas", { params: { query: filtro } }), "ver as metas")
        .itens,
  });
}

export function useMeta(id: string) {
  return useQuery({
    queryKey: chaves.meta(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clicknm/metas/{id}", { params: { path: { id } } }),
        "ver a meta",
      ),
  });
}

export function useCriarMeta() {
  return useMutation({
    mutationFn: async (corpo: NovaMeta) =>
      exigirMeta(
        await cliente.POST("/v1/clicknm/metas", { params: { header: chaveNova() }, body: corpo }),
        "criar a meta",
      ),
    onSuccess: useReler(),
  });
}

export function useEditarMeta(id: string) {
  return useMutation({
    mutationFn: async (mudanca: EdicaoDaMeta) =>
      exigirMeta(
        await cliente.PATCH("/v1/clicknm/metas/{id}", {
          params: { path: { id } },
          body: mudanca,
        }),
        "editar a meta",
      ),
    onSuccess: useReler(),
  });
}

export function useApagarMeta(id: string) {
  return useMutation({
    mutationFn: async () =>
      semCorpo(
        await cliente.DELETE("/v1/clicknm/metas/{id}", { params: { path: { id } } }),
        "apagar a meta",
      ),
    onSuccess: useReler(),
  });
}
