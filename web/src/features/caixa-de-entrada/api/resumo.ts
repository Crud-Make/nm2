import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves, INTERVALO_DE_ATUALIZACAO } from "./chaves";

// sob a chave da conversa: o que relê a conversa relê o resumo junto
const chaveDoResumo = (id: string) =>
  [...chaves.conversa(id), "resumo"] as const;

// o resumo muda a cada turno fechado (spec 018, cenário 24); relê no mesmo ritmo da conversa
export function useResumo(id: string) {
  return useQuery({
    queryKey: chaveDoResumo(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/conversas/{id}/resumo", {
          params: { path: { id } },
        }),
        "ler resumo",
      ),
    refetchInterval: INTERVALO_DE_ATUALIZACAO,
  });
}
