import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";

// a API relê o evento no Google: o card mostra a hora nova se mexeram lá (cenário 14)
export function useReuniaoAtual(conversaId: string) {
  return useQuery({
    queryKey: chaves.reunioes(conversaId),
    queryFn: async () => {
      const resultado = await cliente.GET("/v1/conversas/{id}/reunioes", {
        params: { path: { id: conversaId } },
      });
      // vêm da mais recente para a mais antiga; o card mostra só a última
      return exigir(resultado, "listar reuniões").itens[0] ?? null;
    },
  });
}
