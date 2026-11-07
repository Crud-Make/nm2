import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { chaveNova, useReler } from "./comum";

type Esquemas = components["schemas"];

export type SprintsDaPasta = Esquemas["SprintsDaPasta"];
export type ConfigSprints = Esquemas["ConfigSprints"];
export type EntradaConfigSprints = Esquemas["EntradaConfigSprints"];
export type Sprint = Esquemas["Sprint"];
export type Medida = Esquemas["MedidaSprints"];
export type AoFechar = Esquemas["AoFecharSprints"];

export function useSprintsDaPasta(pastaId: string | undefined) {
  return useQuery({
    queryKey: chaves.sprints(pastaId ?? ""),
    enabled: pastaId !== undefined,
    queryFn: async () => {
      const r = await cliente.GET("/v1/clicknm/pastas/{id}/sprints", {
        params: { path: { id: pastaId ?? "" } },
      });
      return exigir(r, "ver as sprints");
    },
  });
}

// ativar cria pasta e listas: a árvore inteira relê
export function useAtivarSprints(espacoId: string) {
  const reler = useReler();
  return useMutation({
    mutationFn: async (corpo: EntradaConfigSprints) => {
      const r = await cliente.POST("/v1/clicknm/espacos/{id}/sprints", {
        params: { path: { id: espacoId } },
        body: corpo,
      });
      return exigir(r, "ativar as sprints");
    },
    onSuccess: () => void reler(),
  });
}

export function useEditarConfigSprints(pastaId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (corpo: EntradaConfigSprints) => {
      const r = await cliente.PATCH("/v1/clicknm/pastas/{id}/sprints", {
        params: { path: { id: pastaId } },
        body: corpo,
      });
      return exigir(r, "salvar a configuração das sprints");
    },
    onSuccess: (dados) => queryClient.setQueryData(chaves.sprints(pastaId), dados),
  });
}

export function useCriarProximaSprint(pastaId: string) {
  const reler = useReler();
  return useMutation({
    mutationFn: async () => {
      const r = await cliente.POST("/v1/clicknm/pastas/{id}/sprints/proxima", {
        params: { path: { id: pastaId }, header: chaveNova() },
      });
      return exigir(r, "criar a próxima sprint");
    },
    onSuccess: () => void reler(),
  });
}

export function useTravarPrevisao(listaId: string) {
  const reler = useReler();
  return useMutation({
    mutationFn: async () => {
      const r = await cliente.POST("/v1/clicknm/listas/{id}/sprint/travar-previsao", {
        params: { path: { id: listaId } },
      });
      return exigir(r, "travar a previsão");
    },
    onSuccess: () => void reler(),
  });
}

// a resposta ao aviso sprint_fechou; o servidor resolve o aviso quando lembra a escolha
export function useMoverAbertas(listaId: string) {
  const queryClient = useQueryClient();
  const reler = useReler();
  return useMutation({
    mutationFn: async (corpo: { mover: boolean; lembrar: boolean }) => {
      const r = await cliente.POST("/v1/clicknm/listas/{id}/sprint/mover-abertas", {
        params: { path: { id: listaId } },
        body: corpo,
      });
      return exigir(r, "responder a sprint fechada");
    },
    onSuccess: () => {
      void reler();
      void queryClient.invalidateQueries({ queryKey: ["avisos"] });
    },
  });
}
