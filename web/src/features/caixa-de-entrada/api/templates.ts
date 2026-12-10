import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

// só os aprovados servem para falar fora da janela; a conferência final é da API (spec 009, comportamento 8)
export function useTemplatesAprovados(ativo: boolean) {
  return useQuery({
    queryKey: ["templates-aprovados"],
    enabled: ativo,
    queryFn: async () => {
      const { itens } = exigir(
        await cliente.GET("/v1/templates"),
        "listar templates",
      );
      return itens.filter((t) => t.situacao === "aprovado");
    },
  });
}
