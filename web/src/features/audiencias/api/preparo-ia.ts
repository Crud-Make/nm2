import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components, paths } from "@/api/esquema";

export type PreparoDaAudiencia = components["schemas"]["PreparoDaAudiencia"];
export type ModoDoPreparo = PreparoDaAudiencia["modo"];
export type PedidoDePreparo =
  paths["/v1/audiencias/{id}/preparo-ia"]["post"]["requestBody"]["content"]["application/json"];

// spec 079: limites do contrato para o texto colado e o comando
export const MAXIMO_DO_TEXTO = 100000;
export const MAXIMO_DO_COMANDO = 2000;

// spec 055: o motivo do 503 vira texto de produto, como o AvisoIA.tsx do NM ONE
const FALHA = "Não foi possível preparar agora.";
const TEXTO_DO_MOTIVO: Record<string, string> = {
  sem_chave: "A IA ainda não foi conectada. Configure na Central de chaves.",
  sem_credito: "O limite de gasto com IA deste mês acabou ou o provedor está sem crédito.",
  chave_invalida: "A chave da IA foi recusada.",
  limite: "A IA está limitando as chamadas agora. Tente em alguns instantes.",
  resposta_invalida: "A IA respondeu de um jeito inesperado. Tente de novo.",
  falha: FALHA,
};

export class ErroDoPreparo extends Error {}

function textoDoErro(status: number, erro: unknown): string {
  if (
    typeof erro === "object" &&
    erro !== null &&
    "motivo" in erro &&
    typeof erro.motivo === "string"
  ) {
    return TEXTO_DO_MOTIVO[erro.motivo] ?? FALHA;
  }
  if (status === 429) return "Muitos pedidos seguidos. Espere um minuto.";
  if (status === 413)
    return "O texto do processo passou do tamanho aceito. Cole só o trecho que importa.";
  if (status === 422)
    return "Confira o texto e o pedido: o pedido precisa ter de 3 a 2.000 caracteres.";
  return FALHA;
}

// só roda no clique (useIaAudiencia.ts:13): cada chamada gasta o crédito de IA do escritório
export function usePrepararAudiencia(id: string) {
  return useMutation({
    mutationFn: async (pedido: PedidoDePreparo) => {
      const { data, error, response } = await cliente.POST("/v1/audiencias/{id}/preparo-ia", {
        params: { path: { id } },
        body: pedido,
      });
      if (!response.ok || data === undefined)
        throw new ErroDoPreparo(textoDoErro(response.status, error));
      return data;
    },
  });
}
