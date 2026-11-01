import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import { chaves } from "./audiencias";

type EdicaoDoItem =
  paths["/v1/itens-barema-audiencia/{id}"]["patch"]["requestBody"]["content"]["application/json"];

// o % de preparo e o semáforo vêm recalculados da API: depois de mexer, relê a audiência
function useRecarregar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.raiz });
}

export function useEditarItem() {
  const recarregar = useRecarregar();
  return useMutation({
    mutationFn: async ({ id, edicao }: { id: string; edicao: EdicaoDoItem }) =>
      exigir(
        await cliente.PATCH("/v1/itens-barema-audiencia/{id}", {
          params: { path: { id } },
          body: edicao,
        }),
        "editar item do barema",
      ),
    onSuccess: recarregar,
  });
}

export function useAdicionarItem(audienciaId: string) {
  const recarregar = useRecarregar();
  return useMutation({
    mutationFn: async (rotulo: string) =>
      exigir(
        await cliente.POST("/v1/audiencias/{id}/barema", {
          params: { path: { id: audienciaId } },
          body: { rotulo },
        }),
        "adicionar item ao barema",
      ),
    onSuccess: recarregar,
  });
}

export function useRemoverItem() {
  const recarregar = useRecarregar();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/itens-barema-audiencia/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new Error(`remover item do barema: status ${response.status}`);
    },
    onSuccess: recarregar,
  });
}
