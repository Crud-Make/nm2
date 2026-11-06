import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaveNova, useReler, type Corpo } from "./comum";

export type PedidoDeLote = Corpo<"/v1/tarefas/lote", "post">;
export type AcaoDeLote = PedidoDeLote["acao"];

// cada tarefa roda na sua transação: a resposta diz, item a item, o que deu certo
export function useLote() {
  return useMutation({
    mutationFn: async (pedido: PedidoDeLote) =>
      exigir(
        await cliente.POST("/v1/tarefas/lote", { params: { header: chaveNova() }, body: pedido }),
        "aplicar às tarefas",
      ),
    onSettled: useReler(),
  });
}
