import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type AudienciaDaLista = components["schemas"]["AudienciaDaLista"];

// spec 068, cenário 2: o cartão da próxima audiência pela mesma lista de /audiencias
export function useProximaAudiencia() {
  return useQuery({
    queryKey: ["painel", "proxima-audiencia"] as const,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/audiencias", {
          params: { query: { proximas: true, porPagina: 1 } },
        }),
        "ver a próxima audiência",
      ).itens[0] ?? null,
  });
}

// spec 068, cenário 5: as audiências do mês da Minha Agenda
export function useAudienciasDoMes(de: string, ate: string) {
  return useQuery({
    queryKey: ["painel", "audiencias-do-mes", de] as const,
    // shortcut: uma página de 50 cobre o mês de uma pessoa; acima disso o calendário mostra as primeiras
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/audiencias", {
          params: { query: { proximas: false, de, ate, porPagina: 50 } },
        }),
        "ver as audiências do mês",
      ).itens,
  });
}
