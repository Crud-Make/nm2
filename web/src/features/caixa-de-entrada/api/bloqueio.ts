import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";

// só o admin; fica registrado quem desbloqueou (spec 008, cenário 7)
export function useDesbloquearCliente(conversaId: string, contatoId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.POST("/v1/contatos/{id}/desbloquear", {
          params: { path: { id: contatoId } },
        }),
        "desbloquear cliente",
      ),
    onSuccess: () => {
      void queryClient.invalidateQueries({
        queryKey: chaves.conversa(conversaId),
      });
      void queryClient.invalidateQueries({ queryKey: chaves.listas });
    },
  });
}
