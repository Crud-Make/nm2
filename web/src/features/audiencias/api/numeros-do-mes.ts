import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./audiencias";

export type NumerosDoMes = components["schemas"]["NumerosDoMesAudiencias"];

// spec 080, item 1: o painel do mês (AAAA-MM, fuso de São Paulo)
export function useNumerosDoMes(mes: string) {
  return useQuery({
    queryKey: chaves.numeros(mes),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/audiencias/numeros-do-mes", {
          params: { query: { mes } },
        }),
        "ver os números do mês",
      ),
    placeholderData: keepPreviousData,
  });
}
