import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

import type { Periodo } from "./painel";

export type MetaFinanceira = components["schemas"]["MetaFinanceira"];
export type TarefaMeta = components["schemas"]["TarefaMeta"];
export type CorpoDaMeta =
  paths["/v1/metas-financeiras"]["put"]["requestBody"]["content"]["application/json"];

const chaves = {
  metas: (periodo: Periodo) => ["financeiro", "metas", periodo] as const,
  equipe: ["financeiro", "equipe"] as const,
};

// a meta e o falta mudam no painel junto com a lista de metas
function useReler() {
  const qc = useQueryClient();
  return () =>
    Promise.all([
      qc.invalidateQueries({ queryKey: ["financeiro", "metas"] }),
      qc.invalidateQueries({ queryKey: ["financeiro", "painel"] }),
    ]);
}

export function useMetas(periodo: Periodo, ligado = true) {
  return useQuery({
    queryKey: chaves.metas(periodo),
    enabled: ligado,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/metas-financeiras", { params: { query: { periodo } } }),
        "listar metas",
      ).itens,
  });
}

// pessoas que podem ser responsáveis por uma tarefa da meta
export function useEquipeDaMeta(ligado: boolean) {
  return useQuery({
    queryKey: chaves.equipe,
    enabled: ligado,
    queryFn: async () => exigir(await cliente.GET("/v1/usuarios"), "listar equipe").itens,
  });
}

// uma chave por diálogo aberto: a nova tentativa reaproveita a mesma (Idempotency-Key)
export function useSalvarMeta() {
  const reler = useReler();
  return useMutation({
    mutationFn: async (v: { chave: string; corpo: CorpoDaMeta }) =>
      exigir(
        await cliente.PUT("/v1/metas-financeiras", {
          params: { header: { "Idempotency-Key": v.chave } },
          body: v.corpo,
        }),
        "salvar meta",
      ),
    onSuccess: reler,
  });
}

export function useApagarMeta() {
  const reler = useReler();
  return useMutation({
    mutationFn: async (id: string) => {
      const r = await cliente.DELETE("/v1/metas-financeiras/{id}", {
        params: { path: { id } },
      });
      if (!r.response.ok) exigir(r, "apagar meta");
    },
    onSuccess: reler,
  });
}

export function useMarcarTarefa() {
  const reler = useReler();
  return useMutation({
    mutationFn: async (v: { id: string; concluida: boolean }) =>
      exigir(
        await cliente.PATCH("/v1/tarefas-meta/{id}", {
          params: { path: { id: v.id } },
          body: { concluida: v.concluida },
        }),
        "marcar tarefa",
      ),
    onSuccess: reler,
  });
}
