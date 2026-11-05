import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

// texto da cobrança montado pelo servidor com os marcadores e o PIX; nada é enviado (spec 038, item 28)
export function useCobranca(parcelaId: string) {
  return useQuery({
    queryKey: ["financeiro", "cobranca", parcelaId] as const,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/parcelas/{id}/cobranca", {
          params: { path: { id: parcelaId } },
        }),
        "montar a cobrança",
      ),
  });
}

// envia pela Meta oficial e grava cobradoEm (spec 038, itens 28 a 29a)
export function useCobrar(parcelaId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (v: { texto: string; chaveIdempotencia: string }) =>
      exigir(
        await cliente.POST("/v1/parcelas/{id}/cobrar", {
          params: { path: { id: parcelaId } },
          body: v,
        }),
        "enviar a cobrança",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["honorarios"] }),
  });
}
