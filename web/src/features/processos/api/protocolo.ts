import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";
import { exigir } from "@/api/erro";

import type { Situacao } from "../tipos";
import { ErroDaIa, textoDoErroDaIa } from "./ia";
import { chaves } from "./processos";

export type ProtocoloLido = components["schemas"]["ProtocoloLido"];

const SEM_TEXTO =
  "Não foi possível ler texto neste PDF. Se ele for escaneado, cadastre os dados à mão.";

// spec 055-B: a IA só lê e propõe; nada é gravado nesta chamada
export function useLerProtocolo() {
  return useMutation({
    mutationFn: async (corpo: { texto: string; nomeArquivo: string }) => {
      const { data, error, response } = await cliente.POST("/v1/processos/protocolo-ia", {
        body: corpo,
      });
      if (response.status === 422) throw new ErroDaIa(SEM_TEXTO);
      if (!response.ok || data === undefined)
        throw new ErroDaIa(textoDoErroDaIa(response.status, error));
      return data;
    },
  });
}

export interface Confirmacao {
  processo: {
    numeroCnj: string;
    contatoId?: string;
    area?: string;
    parteContraria?: string;
    situacao: Situacao;
    segredoJustica: boolean;
  };
  movimentacao: { dataMovimento: string; texto: string };
}

// como no NM ONE (ProtocoloInteligenteModal.tsx:126): número já cadastrado só ganha a movimentação
export function useConfirmarProtocolo() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ processo, movimentacao }: Confirmacao) => {
      const r = await cliente.POST("/v1/processos", { body: processo });
      const cadastrado = exigir(r, "cadastrar processo");
      await exigir(
        await cliente.POST("/v1/processos/{id}/movimentacoes", {
          params: { path: { id: cadastrado.id } },
          body: movimentacao,
        }),
        "lançar movimentação",
      );
      return { id: cadastrado.id, jaExistia: r.response.status === 200 };
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}
