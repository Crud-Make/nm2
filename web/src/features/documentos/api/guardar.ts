import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type PastaEncontrada = components["schemas"]["ClienteDaCarteira"];
// o que o "Guardar na pasta" mostra da pasta: vale a da busca ou a já aberta (spec 071, item 14)
export type PastaDoGuardar = Pick<PastaEncontrada, "id" | "nome" | "cpfCnpj" | "area">;
export type ItemPendente = components["schemas"]["ItemBarema"];
// Só as origens que o upload aceita; "importacao" e "agente" vêm do servidor.
export type OrigemDoDocumento = Exclude<
  components["schemas"]["AnexoCliente"]["origem"],
  "importacao" | "agente"
>;

// pasta por nome ou CPF (NM ONE GuardarNaPasta.tsx:52-62); a busca é do servidor
export function usePastas(busca: string) {
  return useQuery({
    queryKey: ["documentos", "pastas", busca],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes", {
          params: { query: { busca: busca || undefined, porPagina: 50 } },
        }),
        "buscar pastas",
      ).itens,
  });
}

// itens pendentes do barema da pasta (NM ONE useGuardarDocumento.ts:20-35)
export function useItensPendentes(pastaId: string | undefined) {
  return useQuery({
    queryKey: ["documentos", "pendentes", pastaId],
    enabled: pastaId !== undefined,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes/{id}/barema", {
          params: { path: { id: pastaId ?? "" } },
        }),
        "ver barema",
      ).itens.filter((item) => item.status === "pendente"),
  });
}

interface Guardar {
  pastaId: string;
  arquivo: Blob;
  nome: string;
  origem: OrigemDoDocumento;
  itemId: string | null;
}

export interface Guardado {
  anexoId: string;
  // o anexo entrou mas o item não foi marcado: a pessoa marca na pasta
  itemFalhou: boolean;
}

// Duas chamadas, como no NM ONE (useGuardarDocumento.ts:38-60): o POST de anexos ainda não
// recebe o item do barema (spec 031, cenário 33, "numa operação só" fica para o contrato).
export function useGuardarDocumento() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ pastaId, arquivo, nome, origem, itemId }: Guardar): Promise<Guardado> => {
      const file = new File([arquivo], nome, {
        type: arquivo.type || "application/pdf",
      });
      const { id } = exigir(
        await cliente.POST("/v1/clientes/{id}/anexos", {
          params: {
            path: { id: pastaId },
            header: { "Idempotency-Key": crypto.randomUUID() },
          },
          body: { arquivo: file, nome, origem },
          bodySerializer: (corpo) => {
            const dados = new FormData();
            dados.append("arquivo", corpo.arquivo);
            dados.append("nome", nome);
            dados.append("origem", origem ?? "upload");
            return dados;
          },
        }),
        "guardar documento",
      );
      if (itemId === null) return { anexoId: id, itemFalhou: false };
      const { response } = await cliente.PATCH("/v1/itens-barema/{id}", {
        params: { path: { id: itemId } },
        body: { status: "recebido" },
      });
      return { anexoId: id, itemFalhou: !response.ok };
    },
    onSuccess: (_guardado, { pastaId }) => {
      void queryClient.invalidateQueries({
        queryKey: ["documentos", "pendentes", pastaId],
      });
      void queryClient.invalidateQueries({ queryKey: ["controladoria"] });
    },
  });
}

export function mensagemDoErro(erro: unknown) {
  if (erro instanceof ErroDaApi && erro.status === 413) return "O arquivo passou de 100 MB.";
  if (erro instanceof ErroDaApi && erro.status === 415) return "Esse tipo de arquivo não é aceito.";
  return "Não foi possível guardar. Tente de novo.";
}
