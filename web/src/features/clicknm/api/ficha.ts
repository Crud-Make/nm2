import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import { chaves } from "./chaves";
import { chaveNova, useReler } from "./comum";

export type EdicaoDaTarefa =
  paths["/v1/tarefas/{id}"]["patch"]["requestBody"]["content"]["application/json"];
export type NovaSubtarefa =
  paths["/v1/tarefas/{id}/subtarefas"]["post"]["requestBody"]["content"]["application/json"];

export function useFicha(id: string) {
  return useQuery({
    queryKey: chaves.tarefa(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clicknm/tarefas/{id}", { params: { path: { id } } }),
        "ver a tarefa",
      ),
  });
}

export function useEditarTarefa(id: string) {
  return useMutation({
    mutationFn: async (corpo: EdicaoDaTarefa) =>
      exigir(
        await cliente.PATCH("/v1/tarefas/{id}", { params: { path: { id } }, body: corpo }),
        "editar a tarefa",
      ),
    onSettled: useReler(),
  });
}

// mesma rota da lista; ao fechar, a resposta traz os avisos (subtarefa ou dependência aberta)
export function usePorNoStatus(id: string) {
  return useMutation({
    mutationFn: async (statusId: string) =>
      exigir(
        await cliente.PUT("/v1/clicknm/tarefas/{id}/lugar", {
          params: { path: { id }, header: chaveNova() },
          body: { statusId },
        }),
        "mudar o status da tarefa",
      ),
    onSettled: useReler(),
  });
}

export function useCriarSubtarefa(paiId: string) {
  return useMutation({
    mutationFn: async (corpo: NovaSubtarefa) =>
      exigir(
        await cliente.POST("/v1/tarefas/{id}/subtarefas", {
          params: { path: { id: paiId }, header: chaveNova() },
          body: corpo,
        }),
        "criar subtarefa",
      ),
    onSuccess: useReler(),
  });
}
