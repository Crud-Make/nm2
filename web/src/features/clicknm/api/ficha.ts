import { queryOptions, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import { chaves } from "./chaves";
import { chaveNova, useReler } from "./comum";
import type { Bloco, TarefaCompleta } from "./tipos";

export type EdicaoDaTarefa =
  paths["/v1/tarefas/{id}"]["patch"]["requestBody"]["content"]["application/json"];

const opcoesDaFicha = (id: string) =>
  queryOptions({
    queryKey: chaves.tarefa(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clicknm/tarefas/{id}", { params: { path: { id } } }),
        "ver a tarefa",
      ),
  });

export function useFicha(id: string) {
  return useQuery(opcoesDaFicha(id));
}

const editar = async (id: string, corpo: EdicaoDaTarefa) =>
  exigir(
    await cliente.PATCH("/v1/tarefas/{id}", { params: { path: { id } }, body: corpo }),
    "editar a tarefa",
  );

export function useEditarTarefa(id: string) {
  return useMutation({
    mutationFn: (corpo: EdicaoDaTarefa) => editar(id, corpo),
    onSettled: useReler(),
  });
}

export const descricaoGravada = (tarefa: TarefaCompleta) =>
  JSON.stringify(tarefa.descricaoRica?.blocos ?? []);

// com base, relê a tarefa e só grava se a descrição ainda for aquela; false = outra pessoa mudou e nada foi gravado
// shortcut: a conferência é aqui, não no banco; se duas pessoas gravarem no mesmo segundo vale a última, até a API receber a base
export function useGravarDescricao(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ blocos, base }: { blocos: Bloco[]; base?: string }) => {
      const mudou =
        base !== undefined &&
        descricaoGravada(await queryClient.fetchQuery(opcoesDaFicha(id))) !== base;
      if (mudou) return false;
      await editar(id, { descricaoRica: blocos.length === 0 ? null : { blocos } });
      return true;
    },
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
