import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";

import { ErroComDetalhe, detalheDe } from "../../api/problema";

// o 503 diz no detail se todos os modelos falharam ou se o teto de gasto da IA foi atingido
export class ErroDoConsenso extends ErroComDetalhe {
  constructor(status: number, detalhe: string | undefined) {
    super(status, detalhe, "pedir consenso");
  }
}

export function useConsenso(id: string) {
  return useMutation({
    mutationFn: async (pergunta: string) => {
      const { data, error, response } = await cliente.POST(
        "/v1/minutas/{id}/consenso",
        {
          params: { path: { id } },
          body: { pergunta },
        },
      );
      if (!response.ok || data === undefined) {
        throw new ErroDoConsenso(response.status, detalheDe(error));
      }
      return data;
    },
  });
}
