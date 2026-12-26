import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Informe = components["schemas"]["Informe"];
export type PrioridadeDoInforme = components["schemas"]["PrioridadeDoInforme"];
export type RascunhoDeInforme = { texto: string; prioridade: PrioridadeDoInforme };

const CHAVE = ["painel", "informes"] as const;

// informes ativos (até 12), já na ordem do servidor: prioridade e depois o mais recente (spec 095);
// atualiza sozinho a cada 60 s (spec 088)
export function useInformes() {
  return useQuery({
    queryKey: CHAVE,
    queryFn: async () => exigir(await cliente.GET("/v1/informes"), "listar informes"),
    refetchInterval: 60_000,
  });
}

// cada envio leva uma Idempotency-Key nova: repetir o mesmo envio devolve o mesmo informe
export function useCriarInforme() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (rascunho: RascunhoDeInforme) =>
      exigir(
        await cliente.POST("/v1/informes", {
          params: { header: { "Idempotency-Key": crypto.randomUUID() } },
          body: rascunho,
        }),
        "criar informe",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: CHAVE }),
  });
}

// o admin altera texto e prioridade na própria nota (spec 095)
export function useAlterarInforme() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, ...corpo }: RascunhoDeInforme & { id: string }) =>
      exigir(
        await cliente.PATCH("/v1/informes/{id}", { params: { path: { id } }, body: corpo }),
        "alterar informe",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: CHAVE }),
  });
}

export function useEncerrarInforme() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { error, response } = await cliente.POST("/v1/informes/{id}/encerrar", {
        params: { path: { id } },
      });
      if (!response.ok) exigir({ error, response }, "encerrar informe");
    },
    // 404 = já encerrado por outro admin: recarregar tira da tela do mesmo jeito
    onSettled: () => queryClient.invalidateQueries({ queryKey: CHAVE }),
  });
}
