import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";

export type PropostaDoDocumento = components["schemas"]["PropostaDocumentoInss"];
type Motivo = NonNullable<components["schemas"]["ProblemaLeituraInss"]["motivo"]>;

export const LIMITE_DO_ARQUIVO = 10 * 1024 * 1024;

const POR_MOTIVO: Record<Motivo, string> = {
  "sem-chave":
    "A leitura por IA ainda não está configurada. Cadastre a chave na Central de Chaves.",
  "chave-invalida": "A chave da IA foi recusada. Confira a chave na Central de Chaves.",
  "sem-credito": "A conta da IA está sem crédito. Recarregue e tente de novo.",
  limite: "A IA atingiu o limite de uso. Tente de novo em alguns minutos.",
  falha: "Não consegui ler o documento. Tente de novo em instantes.",
};

function ehMotivo(v: unknown): v is Motivo {
  return typeof v === "string" && v in POR_MOTIVO;
}

function textoDe(corpo: object, chave: "detail" | "title"): string | undefined {
  const v: unknown = Reflect.get(corpo, chave);
  return typeof v === "string" && v !== "" ? v : undefined;
}

// o motivo da 422 diz o que a pessoa pode fazer; sem motivo, vale o texto do servidor
export function mensagemDaLeitura(status: number, corpo: unknown): string {
  if (status === 413) return "O arquivo passa de 10 MB. Envie um PDF ou uma foto menor.";
  if (status === 429) return "Muitas leituras seguidas. Espere um minuto e tente de novo.";
  const obj = typeof corpo === "object" && corpo !== null ? corpo : {};
  const motivo: unknown = Reflect.get(obj, "motivo");
  if (ehMotivo(motivo)) return POR_MOTIVO[motivo];
  if (status === 422) return textoDe(obj, "detail") ?? textoDe(obj, "title") ?? POR_MOTIVO.falha;
  return POR_MOTIVO.falha;
}

export function useLerDocumentoInss() {
  return useMutation<PropostaDoDocumento, Error, File>({
    mutationFn: async (arquivo) => {
      const { data, error, response } = await cliente.POST("/v1/calculos/documentos-inss/leitura", {
        body: { arquivo },
        bodySerializer: () => {
          const dados = new FormData();
          dados.append("arquivo", arquivo);
          return dados;
        },
      });
      if (data === undefined) throw new Error(mensagemDaLeitura(response.status, error));
      return data;
    },
  });
}
