import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";

export type InsightsDoProcesso = components["schemas"]["InsightsDoProcesso"];

// spec 055: o motivo do 503 vira o título do aviso, como o AvisoIA.tsx do NM ONE
const FALHA = "Não foi possível concluir a análise.";
const TEXTO_DO_MOTIVO: Record<string, string> = {
  sem_chave: "A IA ainda não foi conectada. Configure na Central de chaves.",
  sem_credito: "O limite de gasto com IA deste mês acabou ou o provedor está sem crédito.",
  chave_invalida: "A chave da IA foi recusada.",
  limite: "A IA está limitando as chamadas agora. Tente em alguns instantes.",
  resposta_invalida: "A IA respondeu de um jeito inesperado. Tente de novo.",
  falha: FALHA,
};

export class ErroDaIa extends Error {}

export function textoDoErroDaIa(status: number, erro: unknown): string {
  if (
    typeof erro === "object" &&
    erro !== null &&
    "motivo" in erro &&
    typeof erro.motivo === "string"
  ) {
    return TEXTO_DO_MOTIVO[erro.motivo] ?? FALHA;
  }
  if (status === 429) return "Muitas análises seguidas. Espere um minuto.";
  if (status === 404) return "Processo não encontrado.";
  return FALHA;
}

// só roda no clique: cada chamada gasta o crédito de IA do escritório
export function useInsightsDoProcesso(id: string) {
  return useMutation({
    mutationFn: async () => {
      const { data, error, response } = await cliente.POST("/v1/processos/{id}/insights-ia", {
        params: { path: { id } },
      });
      if (!response.ok || data === undefined)
        throw new ErroDaIa(textoDoErroDaIa(response.status, error));
      return data;
    },
  });
}
