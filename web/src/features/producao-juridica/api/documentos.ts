import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";

import { chaves } from "./chaves";
import type { DocumentoProducao, StatusDocumentoProducao, TipoProducao } from "./tipos";

// a aba mostra só os recentes, como o NM ONE (seis)
export function useDocumentosRecentes(tipo: TipoProducao) {
  return useQuery({
    queryKey: chaves.listaDeDocumentos(tipo),
    queryFn: async () => {
      const resposta = await cliente.GET("/v1/documentos-producao", {
        params: { query: { tipo, porPagina: 6 } },
      });
      return exigir(resposta, "listar documentos").itens;
    },
  });
}

export function useDocumento(id: string) {
  return useQuery({
    queryKey: chaves.documento(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/documentos-producao/{id}", { params: { path: { id } } }),
        "abrir documento",
      ),
  });
}

interface Gerar {
  modeloId: string;
  clienteId?: string;
  processoId?: string;
  movimentacaoId?: string;
  preencherQualificacao: boolean;
  // a mesma chave devolve o mesmo documento: clicar duas vezes não gera dois
  chave: string;
}

export function useGerarDocumento() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ chave, ...body }: Gerar) =>
      exigir(
        await cliente.POST("/v1/documentos-producao", {
          params: { header: { "Idempotency-Key": chave } },
          body,
        }),
        "gerar documento",
      ),
    onSuccess: (doc) => {
      queryClient.setQueryData(chaves.documento(doc.id), doc);
      return queryClient.invalidateQueries({ queryKey: chaves.documentos });
    },
  });
}

export interface Salvar {
  id: string;
  nome: string;
  conteudo: string;
  status: StatusDocumentoProducao;
  versao: number;
}

export function useSalvarDocumento() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, ...body }: Salvar): Promise<DocumentoProducao> =>
      exigir(
        await cliente.PUT("/v1/documentos-producao/{id}", { params: { path: { id } }, body }),
        "salvar documento",
      ),
    onSuccess: (doc) => {
      queryClient.setQueryData(chaves.documento(doc.id), doc);
      return queryClient.invalidateQueries({ queryKey: chaves.documentos });
    },
  });
}

export function useApagarDocumento() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/documentos-producao/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "apagar documento");
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.documentos }),
  });
}
