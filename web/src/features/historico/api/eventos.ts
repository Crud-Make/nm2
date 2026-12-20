import { useInfiniteQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";

import { chavesDoHistorico } from "./fotografias";
import { exigirDoHistorico } from "./tipos";

const TAMANHO = 50;

// histórico imutável das mudanças de permissão, do mais novo ao mais antigo; "Carregar mais" pelo cursor
export function useEventosDePermissao(id: string, idExterno: string | undefined) {
  return useInfiniteQuery({
    queryKey: [...chavesDoHistorico.eventos(id), idExterno ?? ""],
    initialPageParam: "",
    queryFn: async ({ pageParam }) =>
      exigirDoHistorico(
        await cliente.GET("/v1/historico/fotografias/{id}/permissoes/eventos", {
          params: {
            path: { id },
            query: {
              ...(idExterno === undefined ? {} : { idExterno }),
              ...(pageParam === "" ? {} : { cursor: pageParam }),
              tamanho: TAMANHO,
            },
          },
        }),
      ),
    getNextPageParam: (ultima) => ultima.proximoCursor,
  });
}
