import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

export function useEquipe() {
  return useQuery({
    queryKey: ["recebimentos", "equipe"] as const,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/usuarios"), "listar equipe").itens,
  });
}

export function useClientes(busca: string) {
  return useQuery({
    queryKey: ["recebimentos", "clientes", busca] as const,
    enabled: busca.length >= 2,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes", {
          params: { query: { busca, porPagina: 8 } },
        }),
        "buscar clientes",
      ).itens,
  });
}
