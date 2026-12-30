import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type CacoAvaliacao = components["schemas"]["CacoAvaliacao"];
export type CacoMemoria = components["schemas"]["CacoMemoria"];
export type CacoAcao = components["schemas"]["CacoAcao"];
export type CacoConfig = components["schemas"]["CacoConfig"];
export type CacoPesquisa = components["schemas"]["CacoPesquisa"];

const chaveMemorias = ["caco", "memorias"] as const;
export const chaveAcoes = ["caco", "acoes"] as const;
const chaveConfig = ["caco", "config"] as const;

export function useMemoriasDoCaco() {
  return useQuery({
    queryKey: chaveMemorias,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/caco/memorias"), "listar o que o Caco lembra").itens,
  });
}

export function useEditarMemoria() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (p: { id: string; texto: string }) =>
      exigir(
        await cliente.PATCH("/v1/caco/memorias/{id}", {
          params: { path: { id: p.id } },
          body: { texto: p.texto },
        }),
        "corrigir a memória",
      ),
    onSuccess: () => void qc.invalidateQueries({ queryKey: chaveMemorias }),
  });
}

export function useApagarMemoria() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const r = await cliente.DELETE("/v1/caco/memorias/{id}", { params: { path: { id } } });
      if (!r.response.ok) exigir(r, "apagar a memória");
    },
    onSuccess: () => void qc.invalidateQueries({ queryKey: chaveMemorias }),
  });
}

export function useAcoesDoCaco() {
  return useQuery({
    queryKey: chaveAcoes,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/caco/acoes"), "listar o que o Caco fez").itens,
  });
}

export function useDesfazerAcao() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const r = await cliente.POST("/v1/caco/acoes/{id}/desfazer", { params: { path: { id } } });
      if (!r.response.ok) exigir(r, "desfazer a ação");
    },
    onSettled: () => void qc.invalidateQueries({ queryKey: chaveAcoes }),
  });
}

// spec 115: só admin (a rota responde 403 aos outros)
export function usePesquisasDoCaco() {
  return useQuery({
    queryKey: ["caco", "pesquisas"],
    queryFn: async () =>
      exigir(await cliente.GET("/v1/caco/pesquisas"), "listar o que o Caco pesquisou").itens,
  });
}

export function useConfigDoCaco() {
  return useQuery({
    queryKey: chaveConfig,
    queryFn: async () => exigir(await cliente.GET("/v1/caco/config"), "ler a rodada do Caco"),
  });
}

export function useSalvarConfig() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (body: CacoConfig) =>
      exigir(await cliente.PUT("/v1/caco/config", { body }), "salvar a rodada do Caco"),
    onSuccess: (c) => qc.setQueryData(chaveConfig, c),
  });
}

// spec 092: interrupção de emergência, só admin
export function useSuspenderCaco() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      const r = await cliente.POST("/v1/caco/suspender");
      if (!r.response.ok) exigir(r, "suspender o Caco");
    },
    onSettled: () => void qc.invalidateQueries({ queryKey: chaveConfig }),
  });
}

export function useRetomarCaco() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (motivo: string) => {
      const r = await cliente.POST("/v1/caco/retomar", { body: { motivo } });
      if (!r.response.ok) exigir(r, "retomar o Caco");
    },
    onSettled: () => void qc.invalidateQueries({ queryKey: chaveConfig }),
  });
}

export function useAvaliarResposta() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (p: { id: string; nota: 1 | -1; motivo?: string; respostaCerta?: string }) =>
      exigir(
        await cliente.PUT("/v1/caco/mensagens/{id}/avaliacao", {
          params: { path: { id: p.id } },
          body: { nota: p.nota, motivo: p.motivo, respostaCerta: p.respostaCerta },
        }),
        "avaliar a resposta",
      ),
    onSuccess: () => void qc.invalidateQueries({ queryKey: chaveMemorias }),
  });
}
