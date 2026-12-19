import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Pendencia = components["schemas"]["PendenciaCliente"];
export type Alteracao = components["schemas"]["HistoricoPasta"];

// pendências, histórico e importação do ClickUp da pasta (spec 077, itens 3, 5 e 6)
const chavePendencias = (id: string) =>
  ["controladoria", "pendencias", id] as const;
const chaveHistorico = (id: string) =>
  ["controladoria", "historico", id] as const;

export function usePendencias(pastaId: string) {
  return useQuery({
    queryKey: chavePendencias(pastaId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes/{id}/pendencias", {
          params: { path: { id: pastaId } },
        }),
        "listar pendências",
      ).itens,
  });
}

export function useResolverPendencia(pastaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (pid: string) => {
      const { response, error } = await cliente.POST(
        "/v1/clientes/{id}/pendencias/{pid}/resolver",
        { params: { path: { id: pastaId, pid } } },
      );
      if (!response.ok)
        throw new ErroDaApi(
          response.status,
          error?.title,
          "resolver pendência",
        );
    },
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: chavePendencias(pastaId) });
      void qc.invalidateQueries({ queryKey: chaveHistorico(pastaId) });
    },
  });
}

export function useHistorico(pastaId: string) {
  return useQuery({
    queryKey: chaveHistorico(pastaId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes/{id}/historico", {
          params: { path: { id: pastaId } },
        }),
        "listar histórico",
      ).itens,
  });
}

export function useImportarClickUp(pastaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (arquivos: File[]) =>
      exigir(
        await cliente.POST("/v1/clientes/{id}/importacao-clickup", {
          params: { path: { id: pastaId } },
          body: { arquivos: [] },
          bodySerializer: () => {
            const dados = new FormData();
            for (const a of arquivos) dados.append("arquivos", a, a.name);
            return dados;
          },
        }),
        "importar do ClickUp",
      ),
    // a importação mexe na pasta inteira: documentos, tarefas, pendências e histórico
    onSuccess: () => void qc.invalidateQueries({ queryKey: ["controladoria"] }),
  });
}

export function useMoverAnexo(pastaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (v: { anexoId: string; processoId: string | null }) => {
      const { response, error } = await cliente.PATCH(
        "/v1/clientes/{id}/anexos/{aid}",
        {
          params: { path: { id: pastaId, aid: v.anexoId } },
          body: { processoId: v.processoId },
        },
      );
      if (!response.ok)
        throw new ErroDaApi(
          response.status,
          error?.title,
          "mudar o processo do documento",
        );
    },
    onSuccess: () => {
      void qc.invalidateQueries({
        queryKey: ["controladoria", "anexos", pastaId],
      });
      void qc.invalidateQueries({ queryKey: chaveHistorico(pastaId) });
    },
  });
}

// fontes importadas (Drive, ClickUp) ligadas à pasta pelo nome ou CPF do cliente; só leitura
export function useHistoricoImportado(pastaId: string) {
  return useQuery({
    queryKey: ["controladoria", "historico-importado", pastaId],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes/{id}/historico-importado", {
          params: { path: { id: pastaId } },
        }),
        "listar histórico importado",
      ).itens,
  });
}
