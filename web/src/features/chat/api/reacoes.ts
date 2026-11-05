import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaveMensagens } from "./mensagens";

export type Emoji = components["schemas"]["ReacaoChat"]["emoji"];

// os 7 emojis rápidos (spec 041, item 14; lib/chat.ts:3 do NM ONE)
export const EMOJIS: readonly Emoji[] = ["👍", "❤️", "😂", "👏", "⚠️", "✅", "👀"]; // unslop-ignore: é o dado da reação (contrato), não ícone

// a mesma reação de novo tira (item 14): quem chama diz se já tinha
export function useReagir(conversaId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (p: { mensagemId: string; emoji: Emoji; tirar: boolean }) => {
      const opcoes = { params: { path: { id: p.mensagemId, emoji: p.emoji } } };
      const { response } = p.tirar
        ? await cliente.DELETE("/v1/chat/mensagens/{id}/reacoes/{emoji}", opcoes)
        : await cliente.PUT("/v1/chat/mensagens/{id}/reacoes/{emoji}", opcoes);
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "reagir");
    },
    onSuccess: () => void qc.invalidateQueries({ queryKey: chaveMensagens(conversaId) }),
  });
}
