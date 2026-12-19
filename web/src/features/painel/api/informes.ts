import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Informe = components["schemas"]["Informe"];

const CHAVE = ["painel", "informes"] as const;

// informes ativos (até 3, mais recente primeiro); atualiza sozinho a cada 60 s (spec 088)
export function useInformes() {
  return useQuery({
    queryKey: CHAVE,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/informes"), "listar informes"),
    refetchInterval: 60_000,
  });
}

// cada envio leva uma Idempotency-Key nova: repetir o mesmo envio devolve o mesmo informe
export function useCriarInforme() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (texto: string) =>
      exigir(
        await cliente.POST("/v1/informes", {
          params: { header: { "Idempotency-Key": crypto.randomUUID() } },
          body: { texto },
        }),
        "criar informe",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: CHAVE }),
  });
}

export function useEncerrarInforme() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { error, response } = await cliente.POST(
        "/v1/informes/{id}/encerrar",
        {
          params: { path: { id } },
        },
      );
      if (!response.ok) exigir({ error, response }, "encerrar informe");
    },
    // 404 = já encerrado por outro admin: recarregar tira da tela do mesmo jeito
    onSettled: () => queryClient.invalidateQueries({ queryKey: CHAVE }),
  });
}
