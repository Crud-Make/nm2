import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Julgado = components["schemas"]["Julgado"];

// o pedido aceita até 10 julgados
export const MAXIMO_DE_JULGADOS = 10;

interface Busca {
  tema: string;
  documentoIds: string[];
  sigilosa: boolean;
}

// a busca custa IA: só roda no clique, nunca a cada letra
export function useBuscarJurisprudencia() {
  return useMutation({
    mutationFn: async (busca: Busca) =>
      exigir(
        await cliente.POST("/v1/minutas/jurisprudencia", { body: busca }),
        "buscar jurisprudência",
      ).julgados,
  });
}
