import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Anexo = components["schemas"]["AnexoCliente"];
export type OrigemAnexo = Anexo["origem"];

const chave = (pastaId: string) => ["controladoria", "anexos", pastaId] as const;
const idempotencia = () => ({ "Idempotency-Key": crypto.randomUUID() });

// apagar solta o item do barema ligado (cenário 32): a aba e a carteira redesenham
function useRedesenhar(pastaId: string) {
  const queryClient = useQueryClient();
  return () => {
    void queryClient.invalidateQueries({ queryKey: chave(pastaId) });
    void queryClient.invalidateQueries({
      queryKey: ["controladoria", "barema", pastaId],
    });
    void queryClient.invalidateQueries({
      queryKey: ["controladoria", "carteira"],
    });
  };
}

export function useAnexos(pastaId: string) {
  return useQuery({
    queryKey: chave(pastaId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes/{id}/anexos", {
          params: { path: { id: pastaId } },
        }),
        "listar anexos",
      ).itens,
  });
}

export function useEnviarAnexo(pastaId: string) {
  const redesenhar = useRedesenhar(pastaId);
  return useMutation({
    mutationFn: async ({ arquivo, origem }: { arquivo: File; origem: OrigemAnexo }) =>
      exigir(
        await cliente.POST("/v1/clientes/{id}/anexos", {
          params: { path: { id: pastaId }, header: idempotencia() },
          body: { arquivo, origem },
          bodySerializer: (corpo) => {
            const dados = new FormData();
            dados.append("arquivo", corpo.arquivo);
            dados.append("origem", corpo.origem ?? "upload");
            return dados;
          },
        }),
        "enviar anexo",
      ),
    onSuccess: redesenhar,
  });
}

export function useRenomearAnexo(pastaId: string) {
  const redesenhar = useRedesenhar(pastaId);
  return useMutation({
    mutationFn: async ({ id, nome }: { id: string; nome: string }) => {
      const { response, error } = await cliente.PATCH("/v1/anexos-cliente/{id}", {
        params: { path: { id } },
        body: { nome },
      });
      if (!response.ok) throw new ErroDaApi(response.status, error?.title, "renomear anexo");
    },
    onSuccess: redesenhar,
  });
}

export function useApagarAnexo(pastaId: string) {
  const redesenhar = useRedesenhar(pastaId);
  return useMutation({
    mutationFn: async (id: string) => {
      const { response, error } = await cliente.DELETE("/v1/anexos-cliente/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new ErroDaApi(response.status, error?.title, "apagar anexo");
    },
    onSuccess: redesenhar,
  });
}

// pela sessão, sem link público (cenário 31): baixa o arquivo e abre numa aba nova
export function useAbrirAnexo() {
  return useMutation({
    mutationFn: async (id: string) => {
      const { data, response } = await cliente.GET("/v1/anexos-cliente/{id}/arquivo", {
        params: { path: { id } },
        parseAs: "blob",
      });
      if (!response.ok || data === undefined)
        throw new ErroDaApi(response.status, undefined, "abrir anexo");
      const url = URL.createObjectURL(data);
      window.open(url, "_blank", "noopener");
      setTimeout(() => URL.revokeObjectURL(url), 60_000);
    },
  });
}
