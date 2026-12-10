import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { ConversaResumo } from "@/api/tipos";

import { chaves } from "./chaves";

// o CPF vai no corpo e some: não entra em chave, cache nem variável da mutação; volta só o final
export function useDefinirCpf(
  conversaId: string,
  contatoId: string,
  lerCpf: () => string,
) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.PUT("/v1/contatos/{id}/cpf", {
          params: { path: { id: contatoId } },
          body: { cpf: lerCpf() },
        }),
        "gravar CPF",
      ).cpfFinal,
    onSuccess: (cpfFinal) => {
      queryClient.setQueryData<ConversaResumo>(
        chaves.conversa(conversaId),
        (atual) =>
          atual === undefined
            ? atual
            : { ...atual, contato: { ...atual.contato, cpfFinal } },
      );
    },
  });
}
