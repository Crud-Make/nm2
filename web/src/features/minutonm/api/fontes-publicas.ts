import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { exigirComDetalhe } from "./problema";

// spec 066-J: prints do processo, notas técnicas do e-NatJus e contratos do PNCP como fontes da minuta

export type ResultadoNatJus = components["schemas"]["ResultadoFontePublica"];
export type ContratoPNCP = components["schemas"]["ContratoPNCP"];

// o print vai como o áudio (multipart) e volta em extraindo: a IA lê a imagem em segundo plano
export function useEnviarPrint(contatoId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (arquivo: File) =>
      exigirComDetalhe(
        await cliente.POST("/v1/contatos/{id}/documentos-minuta/print", {
          params: { path: { id: contatoId } },
          body: { arquivo },
          bodySerializer: (corpo) => {
            const f = new FormData();
            f.append("arquivo", corpo.arquivo);
            return f;
          },
        }),
        "enviar print",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.documentos(contatoId) }),
  });
}

// a imagem do print para a galeria (blob com a sessão)
export function useImagemDoPrint(id: string) {
  return useQuery({
    queryKey: ["minutonm", "print", id],
    staleTime: Infinity,
    queryFn: async () => {
      const { response } = await cliente.GET("/v1/documentos-minuta/{id}/imagem", {
        params: { path: { id } },
        parseAs: "blob",
      });
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "ler print");
      return URL.createObjectURL(await response.blob());
    },
  });
}

export function useBuscaNatJus() {
  return useMutation({
    mutationFn: async (q: string) =>
      exigirComDetalhe(
        await cliente.GET("/v1/natjus/busca", { params: { query: { q } } }),
        "buscar no NatJus",
      ),
  });
}

export interface FiltroPNCP {
  cnpj: string;
  objeto?: string;
  dataInicial?: string;
  dataFinal?: string;
}

export function useBuscaPNCP() {
  return useMutation({
    mutationFn: async (query: FiltroPNCP) =>
      exigirComDetalhe(
        await cliente.GET("/v1/pncp/contratos", { params: { query } }),
        "buscar no PNCP",
      ).contratos,
  });
}
