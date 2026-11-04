import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";

interface Pergunta {
  mensagem: string;
  historico: { papel: "usuario" | "assistente"; texto: string }[];
  anexo: { nome: string; texto: string } | null;
}

// cenários 29-31: o motivo vira texto de produto; a tela devolve a pergunta ao campo
const FALHA = "Não foi possível responder agora.";
const TEXTO_DO_MOTIVO: Record<string, string> = {
  sem_chave: "A IA ainda não foi conectada. Configure na Central de chaves.",
  sem_credito: "O limite de gasto com IA deste mês acabou ou o provedor está sem crédito.",
  chave_invalida: "A chave da IA foi recusada.",
  limite: "A IA está limitando as chamadas agora. Tente em alguns instantes.",
  falha: FALHA,
};

export class ErroDaIa extends Error {}

function textoDoErro(status: number, erro: unknown): string {
  if (typeof erro === "object" && erro !== null) {
    if ("motivo" in erro && typeof erro.motivo === "string" && erro.motivo in TEXTO_DO_MOTIVO) {
      return TEXTO_DO_MOTIVO[erro.motivo] ?? FALHA;
    }
    if (status === 422 && "title" in erro && typeof erro.title === "string") return erro.title;
  }
  if (status === 429) return "Muitas perguntas seguidas. Espere um minuto.";
  if (status === 413) return "O anexo passou do tamanho aceito.";
  if (status === 401) return "Sua sessão expirou. Entre de novo.";
  return FALHA;
}

export function motivoDoErro(erro: unknown): string {
  return erro instanceof ErroDaIa ? erro.message : "Não foi possível falar com a IA.";
}

export function usePerguntarIaJuridica() {
  return useMutation({
    mutationFn: async ({ mensagem, historico, anexo }: Pergunta) => {
      const { data, error, response } = await cliente.POST("/v1/ia-juridica/perguntar", {
        body: {
          pergunta: mensagem,
          historico,
          ...(anexo !== null && { anexo: anexo.texto, anexoNome: anexo.nome }),
        },
      });
      if (!response.ok || data === undefined)
        throw new ErroDaIa(textoDoErro(response.status, error));
      return data;
    },
  });
}
