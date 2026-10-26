import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

export type AcaoDaSugestao =
  paths["/v1/minutas/{id}/sugestao"]["post"]["requestBody"]["content"]["application/json"]["acao"];

// o 503 diz no detail o que falta (provedor fora, lento ou sem chave)
export class ErroDaSugestao extends ErroDaApi {
  readonly detalhe: string | undefined;
  constructor(status: number, detalhe: string | undefined) {
    super(status, undefined, "sugerir trecho");
    this.detalhe = detalhe;
  }
}

function detalheDe(erro: unknown): string | undefined {
  if (typeof erro === "object" && erro !== null && "detail" in erro) {
    return typeof erro.detail === "string" ? erro.detail : undefined;
  }
  return undefined;
}

export function useSugestao(id: string) {
  return useMutation({
    mutationFn: async (body: { trecho: string; acao: AcaoDaSugestao }) => {
      const { data, error, response } = await cliente.POST("/v1/minutas/{id}/sugestao", {
        params: { path: { id } },
        body,
      });
      if (!response.ok || data === undefined) {
        throw new ErroDaSugestao(response.status, detalheDe(error));
      }
      return data.texto;
    },
  });
}

// o nome de quem comenta vai junto com o comentário
export function useEu() {
  return useQuery({
    queryKey: ["eu"],
    staleTime: Infinity,
    queryFn: async () => exigir(await cliente.GET("/v1/eu"), "ler sessão"),
  });
}
