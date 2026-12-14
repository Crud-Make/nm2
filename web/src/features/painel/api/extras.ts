import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

export function useTempoMedioDeResposta() {
  return useQuery({
    queryKey: ["painel", "tempo-de-resposta"] as const,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/atendimentos/resumo"), "ver tempo de resposta")
        .primeiraRespostaMedioSegundos,
  });
}
