import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type MensagemConversa = components["schemas"]["MensagemConversa"];

const INTERVALO_RESPONDENDO_MS = 2000;

const chaveDaConversa = (minutaId: string) =>
  ["minutonm", "conversa", minutaId] as const;

// modo Chat (spec 056, item 6): relê a cada 2 s enquanto a resposta está sendo escrita
export function useConversa(minutaId: string) {
  return useQuery({
    queryKey: chaveDaConversa(minutaId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/minutas/{id}/conversa", {
          params: { path: { id: minutaId } },
        }),
        "ler conversa",
      ),
    refetchInterval: (consulta) =>
      consulta.state.data?.respondendo === true
        ? INTERVALO_RESPONDENDO_MS
        : false,
  });
}

// 409: resposta ainda sendo escrita ou conversa descartada; 422: conversa cheia
export function useEnviarMensagem(minutaId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: { texto: string; chaveIdempotencia: string }) =>
      exigir(
        await cliente.POST("/v1/minutas/{id}/conversa", {
          params: { path: { id: minutaId } },
          body,
        }),
        "mandar mensagem",
      ),
    onSuccess: (conversa) =>
      queryClient.setQueryData(chaveDaConversa(minutaId), conversa),
  });
}

// o 409 diz que a conversa mudou fora desta tela: relê a conversa e a minuta (descartada em outra aba),
// na chave do MinutoNM e na do editor, que é quem mostra a conversa (como no useRecarregarRoteiro)
export function useRecarregarConversa(minutaId: string) {
  const queryClient = useQueryClient();
  return () =>
    Promise.all(
      [
        chaveDaConversa(minutaId),
        chaves.minuta(minutaId),
        ["minutas", minutaId],
      ].map((queryKey) => queryClient.invalidateQueries({ queryKey })),
    );
}
