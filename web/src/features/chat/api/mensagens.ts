import {
  useInfiniteQuery,
  useMutation,
  useQueryClient,
} from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chat";

export type MensagemChat = components["schemas"]["MensagemChat"];

export const chaveMensagens = (id: string) =>
  ["chat", "mensagens", id] as const;

function releLista(qc: ReturnType<typeof useQueryClient>) {
  void qc.invalidateQueries({ queryKey: chaves.listas });
  void qc.invalidateQueries({ queryKey: chaves.naoLidas });
  void qc.invalidateQueries({ queryKey: chaves.mencoes }); // ler zera as marcações (spec 074, cenário 10)
}

// Páginas de 50 vindas do cursor "anteriores" (spec 041, item 5): a primeira é a mais recente.
export function useMensagens(id: string) {
  return useInfiniteQuery({
    queryKey: chaveMensagens(id),
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/chat/conversas/{id}/mensagens", {
          params: {
            path: { id },
            query: pageParam === undefined ? {} : { antes: pageParam },
          },
        }),
        "ler mensagens",
      ),
    getNextPageParam: (pagina) => pagina.anteriores,
  });
}

export function useMarcarLida() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.POST("/v1/chat/conversas/{id}/lida", {
        params: { path: { id } },
      });
      if (!response.ok)
        throw new ErroDaApi(response.status, undefined, "marcar como lida");
    },
    onSuccess: () => releLista(qc),
  });
}

export function useEnviarTexto(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (corpo: {
      texto: string;
      idCliente: string;
      respostaAId?: string;
      pastaClienteId?: string;
    }) =>
      exigir(
        await cliente.POST("/v1/chat/conversas/{id}/mensagens", {
          params: { path: { id } },
          body: corpo,
        }),
        "enviar mensagem",
      ),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: chaveMensagens(id) });
      releLista(qc);
    },
  });
}
