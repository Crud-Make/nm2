import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Lista =
  paths["/v1/recebimentos"]["get"]["responses"]["200"]["content"]["application/json"];
export type Recebimento = Lista["itens"][number];
export type NovoRecebimento =
  paths["/v1/recebimentos"]["post"]["requestBody"]["content"]["application/json"];
export type StatusRecebimento =
  paths["/v1/recebimentos/{id}"]["patch"]["requestBody"]["content"]["application/json"]["status"];

const CHAVE = ["recebimentos"] as const;

export function useRecebimentos() {
  return useQuery({
    queryKey: CHAVE,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/recebimentos", {
          params: { query: { status: "aguardando" } },
        }),
        "listar recebimentos",
      ),
  });
}

export function useCreateRecebimento() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({
      corpo,
      chave,
    }: {
      corpo: NovoRecebimento;
      chave: string;
    }) =>
      exigir(
        await cliente.POST("/v1/recebimentos", {
          params: { header: { "Idempotency-Key": chave } },
          body: corpo,
        }),
        "criar recebimento",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: CHAVE }),
  });
}

export function useUpdateRecebimentoStatus() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({
      id,
      status,
      chave,
    }: {
      id: string;
      status: StatusRecebimento;
      chave: string;
    }) =>
      exigir(
        await cliente.PATCH("/v1/recebimentos/{id}", {
          params: { path: { id }, header: { "Idempotency-Key": chave } },
          body: { status },
        }),
        "mudar status do recebimento",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: CHAVE }),
  });
}

export function mensagemDoErro(erro: unknown, padrao: string): string {
  if (
    !(erro instanceof ErroDaApi) ||
    erro.titulo === undefined ||
    erro.status >= 500
  ) {
    return padrao;
  }
  return erro.titulo;
}
