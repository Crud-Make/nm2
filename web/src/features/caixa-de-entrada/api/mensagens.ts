import {
  useInfiniteQuery,
  useMutation,
  useQueryClient,
} from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { ConversaResumo } from "@/api/tipos";

import { chaves, INTERVALO_DE_ATUALIZACAO } from "./chaves";

async function buscarPagina(id: string, antes: string) {
  const query = { antes: antes === "" ? undefined : antes };
  const resultado = await cliente.GET("/v1/conversas/{id}/mensagens", {
    params: { path: { id }, query },
  });
  return exigir(resultado, "ler mensagens");
}

// cada página vem da mais recente para trás; a próxima página é a das mais antigas
export function useMensagens(id: string) {
  return useInfiniteQuery({
    queryKey: chaves.mensagens(id),
    queryFn: ({ pageParam }) => buscarPagina(id, pageParam),
    initialPageParam: "",
    getNextPageParam: (pagina) => pagina.proximoCursor,
    refetchInterval: INTERVALO_DE_ATUALIZACAO,
  });
}

async function marcarLida(id: string, vistaAte: string) {
  const resultado = await cliente.POST("/v1/conversas/{id}/lida", {
    params: { path: { id } },
    body: { vistaAte },
  });
  return exigir(resultado, "marcar como lida");
}

export function useMarcarLida(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (vistaAte: string) => marcarLida(id, vistaAte),
    onSuccess: ({ naoLidas }) => {
      queryClient.setQueryData<ConversaResumo>(chaves.conversa(id), (atual) =>
        atual === undefined ? atual : { ...atual, naoLidas },
      );
      void queryClient.invalidateQueries({ queryKey: chaves.listas });
    },
  });
}
