import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./audiencias";

export type Acordo = components["schemas"]["AcordoAudiencia"];
export type PosAudiencia = components["schemas"]["PosAudiencia"];

// mensagem do 422 (ex.: mínimo acima do máximo, arquivo que não é PDF) ou a genérica
export function mensagemDoErro(erro: unknown, generica: string): string {
  if (erro instanceof ErroDaApi && erro.status === 422 && erro.titulo !== undefined) {
    return erro.titulo;
  }
  if (erro instanceof ErroDaApi && erro.status === 413) return "O PDF passa do limite de 20 MB.";
  return generica;
}

export function useSalvarAcordo(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (acordo: Acordo) =>
      exigir(
        await cliente.PUT("/v1/audiencias/{id}/acordo", {
          params: { path: { id }, header: { "Idempotency-Key": crypto.randomUUID() } },
          body: acordo,
        }),
        "salvar acordo",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.detalhe(id) }),
  });
}

export function useSalvarPos(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (pos: PosAudiencia) =>
      exigir(
        await cliente.PUT("/v1/audiencias/{id}/pos-audiencia", {
          params: { path: { id }, header: { "Idempotency-Key": crypto.randomUUID() } },
          body: pos,
        }),
        "salvar pós-audiência",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.detalhe(id) }),
  });
}

export function useImportarPauta() {
  return useMutation({
    mutationFn: async (p: { sistema: string; mesReferencia: string; arquivo: File }) =>
      exigir(
        await cliente.POST("/v1/pautas-audiencia", {
          params: { header: { "Idempotency-Key": crypto.randomUUID() } },
          body: p,
          bodySerializer: (corpo) => {
            const dados = new FormData();
            dados.append("sistema", corpo.sistema);
            dados.append("mesReferencia", corpo.mesReferencia);
            dados.append("arquivo", corpo.arquivo);
            return dados;
          },
        }),
        "importar pauta",
      ),
  });
}
