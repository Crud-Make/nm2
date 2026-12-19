import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type Habilidade = components["schemas"]["Habilidade"];
type Edicao = Pick<Habilidade, "id" | "nome" | "texto" | "ativa">;

export function useHabilidades() {
  return useQuery({
    queryKey: chaves.habilidades,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/habilidades"), "listar orientações").itens,
  });
}

function useInvalidar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.habilidades });
}

export function useCriarHabilidade() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async (body: { nome: string; texto: string }) =>
      exigir(
        await cliente.POST("/v1/habilidades", { body }),
        "criar orientação",
      ),
    onSuccess: invalidar,
  });
}

export function useEditarHabilidade() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async ({ id, ...body }: Edicao) =>
      exigir(
        await cliente.PUT("/v1/habilidades/{id}", {
          params: { path: { id } },
          body,
        }),
        "editar orientação",
      ),
    onSuccess: invalidar,
  });
}

export function useDesativarHabilidade() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/habilidades/{id}", {
        params: { path: { id } },
      });
      if (!response.ok)
        throw new ErroDaApi(response.status, undefined, "desativar orientação");
    },
    onSuccess: invalidar,
  });
}

export function useOrientarModelo() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({
      id,
      orientacao,
    }: {
      id: string;
      orientacao: string;
    }) =>
      exigir(
        await cliente.PATCH("/v1/modelos-peca/{id}", {
          params: { path: { id } },
          body: { orientacao },
        }),
        "orientar modelo",
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.modelos }),
  });
}
