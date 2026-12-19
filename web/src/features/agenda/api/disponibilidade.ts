import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type Faixa = components["schemas"]["DisponibilidadeUsuario"]["faixas"][number];

const chave = (usuarioId: string) => [...chaves.agenda, "disponibilidade", usuarioId] as const;

export function useDisponibilidade(usuarioId: string) {
  return useQuery({
    queryKey: chave(usuarioId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/agenda/disponibilidade/{id}", {
          params: { path: { id: usuarioId } },
        }),
        "ver horário de trabalho",
      ).faixas,
  });
}

export function useSalvarDisponibilidade(usuarioId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (faixas: Faixa[]) =>
      exigir(
        await cliente.PUT("/v1/agenda/disponibilidade/{id}", {
          params: { path: { id: usuarioId } },
          body: { faixas },
        }),
        "salvar horário de trabalho",
      ).faixas,
    onSuccess: (salvas) => queryClient.setQueryData(chave(usuarioId), salvas),
  });
}
