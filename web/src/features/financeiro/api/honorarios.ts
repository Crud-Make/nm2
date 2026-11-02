import { keepPreviousData, useInfiniteQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Pagina = paths["/v1/honorarios"]["get"]["responses"]["200"]["content"]["application/json"];
export type Honorario = Pagina["itens"][number];
export type Parcela = Honorario["parcelas"][number];

const chaves = { raiz: ["honorarios"] as const };

export function useHonorarios(busca: string) {
  return useInfiniteQuery({
    queryKey: [...chaves.raiz, busca] as const,
    initialPageParam: 1,
    placeholderData: keepPreviousData,
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/honorarios", {
          params: { query: { busca: busca === "" ? undefined : busca, pagina: pageParam } },
        }),
        "listar honorários",
      ),
    getNextPageParam: (ultima, paginas) => {
      if (ultima.itens.length === 0) return undefined;
      const vistos = paginas.reduce((n, p) => n + p.itens.length, 0);
      return vistos < ultima.total ? paginas.length + 1 : undefined;
    },
  });
}
