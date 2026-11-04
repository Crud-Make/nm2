import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Lembrete = components["schemas"]["Lembrete"];
export type StatusDoLembrete = Lembrete["status"];

const CHAVE = ["painel", "lembretes"] as const;

export function useLembretes() {
  return useQuery({
    queryKey: CHAVE,
    queryFn: async () => exigir(await cliente.GET("/v1/lembretes"), "listar lembretes"),
  });
}

export function useMudarStatusDoLembrete() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (p: { id: string; status: StatusDoLembrete }) =>
      exigir(
        await cliente.PATCH("/v1/lembretes/{id}/status", {
          params: { path: { id: p.id } },
          body: { status: p.status },
        }),
        "mudar status do lembrete",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: CHAVE }),
  });
}

export function useCriarLembrete() {
  return useMutation({
    mutationFn: async (p: { chave: string; paraUsuarioId: string; mensagem: string }) =>
      exigir(
        await cliente.POST("/v1/lembretes", {
          params: { header: { "Idempotency-Key": p.chave } },
          body: { paraUsuarioId: p.paraUsuarioId, mensagem: p.mensagem },
        }),
        "criar lembrete",
      ),
  });
}

// A equipe (spec 040): o /v1/usuarios só devolve quem está ativo no escritório.
export function useEquipeDoLembrete() {
  return useQuery({
    queryKey: ["painel", "equipe"] as const,
    queryFn: async () => exigir(await cliente.GET("/v1/usuarios"), "listar a equipe").itens,
  });
}
