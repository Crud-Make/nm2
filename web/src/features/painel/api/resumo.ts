import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

export type ResumoDoDia =
  paths["/v1/painel/resumo-do-dia"]["get"]["responses"]["200"]["content"]["application/json"];

const CHAVE = ["painel", "resumo-do-dia"] as const;

export function useResumoDoDia() {
  return useQuery({
    queryKey: CHAVE,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/painel/resumo-do-dia"), "ver resumo do dia"),
    retry: false,
  });
}

export function useAtualizarResumo() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      exigir(await cliente.POST("/v1/painel/resumo-do-dia"), "atualizar resumo do dia"),
    onSuccess: (dados) => qc.setQueryData(CHAVE, dados),
  });
}
