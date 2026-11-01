import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import type { StatusTarefa } from "../rotulos";

export type Consulta = NonNullable<paths["/v1/tarefas"]["get"]["parameters"]["query"]>;

export const chaves = {
  raiz: ["tarefas"] as const,
  lista: (filtros: Consulta) => ["tarefas", "lista", filtros] as const,
  observacoes: (id: string) => ["tarefas", "observacoes", id] as const,
};

function useInvalidar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.raiz });
}

export function useTarefas(filtros: Consulta) {
  return useQuery({
    queryKey: chaves.lista(filtros),
    queryFn: async () =>
      exigir(await cliente.GET("/v1/tarefas", { params: { query: filtros } }), "listar tarefas"),
    placeholderData: keepPreviousData,
  });
}

export function useMudarStatus() {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async ({ id, status }: { id: string; status: StatusTarefa }) =>
      exigir(
        await cliente.PUT("/v1/tarefas/{id}/status", {
          params: { path: { id } },
          body: { status },
        }),
        "mudar status da tarefa",
      ),
    onSuccess: aoMudar,
  });
}

export function useAlternarAjuda() {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async ({ id, precisaAjuda }: { id: string; precisaAjuda: boolean }) =>
      exigir(
        await cliente.PATCH("/v1/tarefas/{id}", {
          params: { path: { id } },
          body: { precisaAjuda },
        }),
        "pedir ajuda",
      ),
    onSuccess: aoMudar,
  });
}

export function useApagarTarefa() {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async (id: string) => {
      const { error, response } = await cliente.DELETE("/v1/tarefas/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new ErroDaApi(response.status, tituloDe(error), "apagar tarefa");
    },
    onSuccess: aoMudar,
  });
}

function tituloDe(erro: unknown): string | undefined {
  if (typeof erro === "object" && erro !== null && "title" in erro) {
    return typeof erro.title === "string" ? erro.title : undefined;
  }
  return undefined;
}

export function useObservacoes(id: string, aberto: boolean) {
  return useQuery({
    queryKey: chaves.observacoes(id),
    enabled: aberto,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/tarefas/{id}/observacoes", { params: { path: { id } } }),
        "listar observações",
      ),
  });
}

export function useCriarObservacao(id: string) {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async (texto: string) =>
      exigir(
        await cliente.POST("/v1/tarefas/{id}/observacoes", {
          params: { path: { id } },
          body: { texto },
        }),
        "adicionar observação",
      ),
    onSuccess: aoMudar,
  });
}
