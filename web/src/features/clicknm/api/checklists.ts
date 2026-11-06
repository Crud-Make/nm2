import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaveNova, semCorpo, useReler, type Corpo } from "./comum";

export type NovoItem = Corpo<"/v1/clicknm/checklists/{id}/itens", "post">;
export type EdicaoDoItem = Corpo<"/v1/clicknm/checklist-itens/{id}", "patch">;
export type EdicaoDoChecklist = Corpo<"/v1/clicknm/checklists/{id}", "patch">;

const rotas = {
  criarChecklist: async ({ tarefaId, nome }: { tarefaId: string; nome: string }) =>
    exigir(
      await cliente.POST("/v1/tarefas/{id}/checklists", {
        params: { path: { id: tarefaId }, header: chaveNova() },
        body: { nome },
      }),
      "criar checklist",
    ),
  editarChecklist: async ({ id, corpo }: { id: string; corpo: EdicaoDoChecklist }) =>
    exigir(
      await cliente.PATCH("/v1/clicknm/checklists/{id}", { params: { path: { id } }, body: corpo }),
      "editar checklist",
    ),
  apagarChecklist: async (id: string) =>
    semCorpo(
      await cliente.DELETE("/v1/clicknm/checklists/{id}", { params: { path: { id } } }),
      "apagar checklist",
    ),
  criarItem: async ({ checklistId, corpo }: { checklistId: string; corpo: NovoItem }) =>
    exigir(
      await cliente.POST("/v1/clicknm/checklists/{id}/itens", {
        params: { path: { id: checklistId }, header: chaveNova() },
        body: corpo,
      }),
      "criar item",
    ),
  editarItem: async ({ id, corpo }: { id: string; corpo: EdicaoDoItem }) =>
    exigir(
      await cliente.PATCH("/v1/clicknm/checklist-itens/{id}", {
        params: { path: { id } },
        body: corpo,
      }),
      "editar item",
    ),
  apagarItem: async (id: string) =>
    semCorpo(
      await cliente.DELETE("/v1/clicknm/checklist-itens/{id}", { params: { path: { id } } }),
      "apagar item",
    ),
};

// um hook por escrita; no erro também relê, a ordem mostrada pode não valer mais
export function useChecklists() {
  const reler = useReler();
  const comReler = { onSettled: reler };
  return {
    criarChecklist: useMutation({ mutationFn: rotas.criarChecklist, ...comReler }),
    editarChecklist: useMutation({ mutationFn: rotas.editarChecklist, ...comReler }),
    apagarChecklist: useMutation({ mutationFn: rotas.apagarChecklist, ...comReler }),
    criarItem: useMutation({ mutationFn: rotas.criarItem, ...comReler }),
    editarItem: useMutation({ mutationFn: rotas.editarItem, ...comReler }),
    apagarItem: useMutation({ mutationFn: rotas.apagarItem, ...comReler }),
  };
}
