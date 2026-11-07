import { queryOptions, useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { chaveNova, useReler } from "./comum";

type Esquemas = components["schemas"];
export type CampoEmVigor = Esquemas["CampoEmVigor"];
export type ValorCampo = Esquemas["ValorCampo"];
export type TipoCampo = Esquemas["TipoCampo"];
export type OpcaoCampo = Esquemas["OpcaoCampo"];

// o 422 dos campos diz qual campo (campoId) e, ao criar, quais obrigatórios faltam
export class ErroDoCampo extends ErroDaApi {
  readonly campoId: string | undefined;
  readonly faltam: readonly string[];

  constructor(status: number, problema: unknown, operacao: string) {
    const p = typeof problema === "object" && problema !== null ? problema : {};
    super(status, "title" in p && typeof p.title === "string" ? p.title : undefined, operacao);
    this.campoId = "campoId" in p && typeof p.campoId === "string" ? p.campoId : undefined;
    const faltam = "faltam" in p && Array.isArray(p.faltam) ? p.faltam : [];
    this.faltam = faltam.filter((x): x is string => typeof x === "string");
  }
}

interface Resposta<T> {
  data?: T;
  error?: unknown;
  response: Response;
}

function conferir<T>(r: Resposta<T>, operacao: string): T | undefined {
  if (!r.response.ok) throw new ErroDoCampo(r.response.status, r.error, operacao);
  return r.data;
}

function exigirNoCampo<T>(r: Resposta<T>, operacao: string): T {
  const dados = conferir(r, operacao);
  if (dados === undefined) throw new ErroDoCampo(r.response.status, r.error, operacao);
  return dados;
}

export function useCamposDaLista(listaId: string) {
  return useQuery(camposDaLista(listaId));
}

// também para juntar os campos das listas de um espaço, pasta ou do escritório (055-D)
export function camposDaLista(listaId: string) {
  return queryOptions({
    queryKey: chaves.camposDaLista(listaId),
    queryFn: async () => {
      const r = await cliente.GET("/v1/clicknm/listas/{id}/campos", {
        params: { path: { id: listaId } },
      });
      return exigirNoCampo(r, "ver os campos da lista").itens;
    },
  });
}

// null limpa (DELETE); o resto grava pelo PUT, conferido no servidor pelo tipo
async function gravar(tarefaId: string, campoId: string, valor: unknown) {
  const params = { path: { id: tarefaId, campoId } };
  if (valor === null) {
    const r = await cliente.DELETE("/v1/tarefas/{id}/campos/{campoId}", { params });
    conferir(r, "limpar o campo");
    return;
  }
  const r = await cliente.PUT("/v1/tarefas/{id}/campos/{campoId}", { params, body: { valor } });
  exigirNoCampo(r, "gravar o campo");
}

export function useGravarCampo(tarefaId: string, campoId: string) {
  return useMutation({
    mutationFn: (valor: unknown) => gravar(tarefaId, campoId, valor),
    onSettled: useReler(),
  });
}

// a Tabela grava pela linha: a mutação fica na grade (que mostra o erro perto) e o editor some ao gravar
export function useGravarCampoDaLinha() {
  return useMutation({
    mutationFn: (x: { tarefaId: string; campoId: string; valor: unknown }) =>
      gravar(x.tarefaId, x.campoId, x.valor),
    onSettled: useReler(),
  });
}

async function votar(tarefaId: string, campoId: string, voto: boolean) {
  const path = { id: tarefaId, campoId };
  const r = voto
    ? await cliente.POST("/v1/tarefas/{id}/campos/{campoId}/voto", {
        params: { path, header: chaveNova() },
      })
    : await cliente.DELETE("/v1/tarefas/{id}/campos/{campoId}/voto", { params: { path } });
  return exigirNoCampo(r, voto ? "votar" : "tirar o voto");
}

export function useVotar(tarefaId: string, campoId: string) {
  return useMutation({
    mutationFn: (voto: boolean) => votar(tarefaId, campoId, voto),
    onSettled: useReler(),
  });
}

export interface DadosDaSubtarefa {
  descricao: string;
  campos: { campoId: string; valor: unknown }[];
}

// pela rota de criar tarefa (tarefaPaiId põe na lista da pai): só ela leva os campos obrigatórios
export function useCriarSubtarefa(paiId: string) {
  return useMutation({
    mutationFn: async ({ descricao, campos }: DadosDaSubtarefa) => {
      const r = await cliente.POST("/v1/tarefas", {
        params: { header: chaveNova() },
        body: { descricao, tarefaPaiId: paiId, campos },
      });
      return exigirNoCampo(r, "criar subtarefa");
    },
    onSuccess: useReler(),
  });
}
