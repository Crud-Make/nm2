import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type TesteAgente = components["schemas"]["TesteAgente"];
export type VersaoDoTeste = "rascunho" | "publicada";

export interface PedidoDeTeste {
  mensagem: string;
  versao: VersaoDoTeste;
}

// o resultado é deste teste, não do servidor: nada vai para o cache compartilhado
export function useTestarAgente(papel: string) {
  return useMutation({
    mutationFn: async (pedido: PedidoDeTeste) =>
      exigir(
        await cliente.POST("/v1/agentes/{papel}/testar", {
          params: { path: { papel } },
          body: pedido,
        }),
        "testar agente",
      ),
  });
}
