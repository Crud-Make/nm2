import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type RespostaRapida = components["schemas"]["RespostaRapida"];

// lida só com o menu aberto; reabrir relê, então uma resposta apagada some na próxima abertura (regra 16)
export function useRespostasRapidas(aberto: boolean) {
  return useQuery({
    queryKey: ["respostas-rapidas", "menu"],
    enabled: aberto,
    staleTime: 0,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/respostas-rapidas"),
        "listar respostas rápidas",
      ).itens,
  });
}
