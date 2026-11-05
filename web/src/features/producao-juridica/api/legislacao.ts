import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type NormaLegislacao = components["schemas"]["NormaLegislacao"];
export type RespostaLegislacao = components["schemas"]["RespostaLegislacao"];
export type MotivoIaLegislacao = NonNullable<RespostaLegislacao["motivoIA"]>;

// cenários 29-31: sem a IA, os artigos voltam assim mesmo
const TEXTO_DO_MOTIVO: Record<MotivoIaLegislacao, string> = {
  chave_invalida:
    "A chave da IA foi recusada. Os artigos abaixo vieram da busca, sem resumo da IA.",
  sem_credito:
    "O limite de gasto com IA acabou ou o provedor está sem crédito. Os artigos abaixo vieram da busca.",
  limite: "A IA está limitando as chamadas agora. Os artigos abaixo vieram da busca.",
  falha: "Não consegui gerar o resumo, mas a busca funcionou. Os artigos estão abaixo.",
};

export function textoDoMotivo(motivo: MotivoIaLegislacao): string {
  return TEXTO_DO_MOTIVO[motivo];
}

export class ErroDaLegislacao extends Error {}

function textoDoErro(status: number): string {
  if (status === 429) return "Muitas perguntas seguidas. Espere um minuto.";
  if (status === 401) return "Sua sessão expirou. Entre de novo.";
  if (status === 400 || status === 422) return "Escreva a pergunta com um pouco mais de detalhe.";
  return "Não foi possível consultar a legislação agora.";
}

export function useNormas() {
  return useQuery({
    queryKey: chaves.normas,
    queryFn: async () => {
      const { data, error } = await cliente.GET("/v1/legislacao/normas");
      if (error !== undefined || data === undefined) throw new Error("normas");
      return data.itens;
    },
  });
}

export function usePerguntarLegislacao() {
  return useMutation({
    mutationFn: async ({ pergunta, norma }: { pergunta: string; norma?: string }) => {
      const { data, response } = await cliente.POST("/v1/legislacao/perguntas", {
        body: { pergunta, ...(norma !== undefined && { norma }) },
      });
      if (!response.ok || data === undefined)
        throw new ErroDaLegislacao(textoDoErro(response.status));
      return data;
    },
  });
}
