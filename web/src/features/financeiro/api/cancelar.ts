import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

// cancelar não apaga: a situação vira cancelado/cancelada e sai das contas (spec 038, item 8)
function useCancelar(cancelar: (id: string) => Promise<unknown>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: cancelar,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["honorarios"] }),
  });
}

export function useCancelarHonorario() {
  return useCancelar(async (id) =>
    exigir(
      await cliente.POST("/v1/honorarios/{id}/cancelar", {
        params: { path: { id } },
      }),
      "cancelar honorário",
    ),
  );
}

export function useCancelarParcela() {
  return useCancelar(async (id) =>
    exigir(
      await cliente.POST("/v1/parcelas/{id}/cancelar", {
        params: { path: { id } },
      }),
      "cancelar parcela",
    ),
  );
}
