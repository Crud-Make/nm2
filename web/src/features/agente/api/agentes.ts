import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Agente = components["schemas"]["Agente"];
export type Papel = Agente["papel"];

const chaveDosAgentes = ["agentes"] as const;

export function useAgentes() {
  return useQuery({
    queryKey: chaveDosAgentes,
    queryFn: async () => exigir(await cliente.GET("/v1/agentes"), "listar agentes").itens,
  });
}

// o servidor devolve o papel com o estado novo; a lista troca só ele, sem reler
export function useLigarAgente(papel: Papel) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (ligado: boolean) =>
      exigir(
        await cliente.PUT("/v1/agentes/{papel}/ligado", {
          params: { path: { papel } },
          body: { ligado },
        }),
        "ligar agente",
      ),
    onSuccess: (novo) =>
      queryClient.setQueryData<Agente[]>(chaveDosAgentes, (lista) =>
        lista?.map((agente) => (agente.papel === novo.papel ? novo : agente)),
      ),
  });
}
