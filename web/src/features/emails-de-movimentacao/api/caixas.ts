import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";
import { exigir } from "@/api/erro";

export type Caixa = components["schemas"]["CaixaMovimentacao"];
const chave = ["emails-de-movimentacao"] as const;

export function useCaixas() {
  return useQuery({
    queryKey: chave,
    queryFn: async () => exigir(await cliente.GET("/v1/conexoes/outlook/caixas"), "listar caixas"),
  });
}

export function useEquipe() {
  return useQuery({
    queryKey: [...chave, "equipe"],
    queryFn: async () => exigir(await cliente.GET("/v1/usuarios"), "listar equipe").itens,
  });
}

function useInvalidar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chave });
}

export function useCriarCaixa() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async (body: { nome: string; emailOrigem: string; responsavelId?: string }) =>
      exigir(await cliente.POST("/v1/conexoes/outlook/caixas", { body }), "cadastrar caixa"),
    onSuccess: invalidar,
  });
}

export function useLigarCaixa() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async ({ id, ativa }: { id: string; ativa: boolean }) =>
      exigir(
        await cliente.PATCH("/v1/conexoes/outlook/caixas/{id}", {
          params: { path: { id } },
          body: { ativa },
        }),
        "ligar caixa",
      ),
    onSuccess: invalidar,
  });
}

export function useRemoverCaixa() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async (id: string) => {
      const r = await cliente.DELETE("/v1/conexoes/outlook/caixas/{id}", {
        params: { path: { id } },
      });
      if (!r.response.ok) exigir(r, "remover caixa");
    },
    onSuccess: invalidar,
  });
}

export function useEditarCaixa() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async ({
      id,
      nome,
      responsavelId,
    }: {
      id: string;
      nome: string;
      responsavelId: string | null;
    }) =>
      exigir(
        await cliente.PATCH("/v1/conexoes/outlook/caixas/{id}", {
          params: { path: { id } },
          body: { nome, responsavelId },
        }),
        "editar caixa",
      ),
    onSuccess: invalidar,
  });
}
