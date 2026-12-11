import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";

import { ErroComDetalhe, detalheDe, exigirComDetalhe } from "./problema";

export type PlanilhaDoLote = components["schemas"]["PlanilhaLote"];

export interface ArquivoBaixado {
  arquivo: Blob;
  nome: string;
}

interface Resultado {
  data?: Blob;
  error?: unknown;
  response: Response;
}

// o nome vem do Content-Disposition; sem ele (ou com o filename* mal codificado), o nome padrão da tela
export function nomeDaResposta(response: Response, padrao: string): string {
  const cabecalho = response.headers.get("Content-Disposition") ?? "";
  const utf8 = /filename\*=UTF-8''([^;]+)/i.exec(cabecalho)?.[1];
  if (utf8 !== undefined) {
    try {
      return decodeURIComponent(utf8);
    } catch {
      return padrao;
    }
  }
  return /filename="?([^";]+)"?/i.exec(cabecalho)?.[1] ?? padrao;
}

function arquivoDe(
  { data, error, response }: Resultado,
  padrao: string,
  operacao: string,
) {
  if (!response.ok || data === undefined) {
    throw new ErroComDetalhe(response.status, detalheDe(error), operacao);
  }
  return { arquivo: data, nome: nomeDaResposta(response, padrao) };
}

export function useEnviarPlanilha() {
  return useMutation({
    mutationFn: async (arquivo: File) =>
      exigirComDetalhe(
        await cliente.POST("/v1/lotes/planilhas", {
          body: { arquivo },
          bodySerializer: (corpo) => {
            const dados = new FormData();
            dados.append("arquivo", corpo.arquivo);
            return dados;
          },
        }),
        "enviar planilha",
      ),
  });
}

export function useBaixarPlanilhaDoLote(id: string) {
  return useMutation({
    mutationFn: async (): Promise<ArquivoBaixado> =>
      arquivoDe(
        await cliente.GET("/v1/lotes/{id}/planilha", {
          params: { path: { id } },
          parseAs: "blob",
        }),
        "analise-em-lote.csv",
        "baixar planilha",
      ),
  });
}

export function useBaixarDocumentosDoLote(id: string) {
  return useMutation({
    mutationFn: async (): Promise<ArquivoBaixado> =>
      arquivoDe(
        await cliente.GET("/v1/lotes/{id}/documentos", {
          params: { path: { id } },
          parseAs: "blob",
        }),
        "mala-direta.zip",
        "baixar documentos",
      ),
  });
}

export function useBaixarDocxDaLinha(id: string) {
  return useMutation({
    mutationFn: async (numero: number): Promise<ArquivoBaixado> =>
      arquivoDe(
        await cliente.GET("/v1/lotes/{id}/linhas/{numero}/docx", {
          params: { path: { id, numero } },
          parseAs: "blob",
        }),
        `${String(numero).padStart(3, "0")}.docx`,
        "baixar docx da linha",
      ),
  });
}

export function salvarArquivo({ arquivo, nome }: ArquivoBaixado) {
  const url = URL.createObjectURL(arquivo);
  const link = document.createElement("a");
  link.href = url;
  link.download = nome;
  link.click();
  // o navegador precisa do endereço até começar a baixar
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
