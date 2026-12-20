import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";

export type FormatoDoArquivo = "pdf" | "docx" | "xlsx";

export class ErroDoArquivo extends Error {}

function mensagemDoArquivo(status: number, formato: FormatoDoArquivo): string {
  if (status === 503 && formato === "pdf") return "PDF indisponível agora; baixe o Word.";
  if (status === 503) return "O gerador de arquivos está fora agora. Tente de novo em instantes.";
  if (status === 404) return "Este cálculo não foi encontrado. Abra de novo pela lista.";
  if (status === 429) return "Muitos arquivos seguidos. Espere um minuto e tente de novo.";
  return "Não foi possível gerar o arquivo agora. Tente de novo.";
}

function salvar(arquivo: Blob, nome: string) {
  const url = URL.createObjectURL(arquivo);
  const link = document.createElement("a");
  link.href = url;
  link.download = nome;
  link.click();
  // o navegador precisa do endereço até começar a baixar
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

// o nome vem do Content-Disposition do servidor; sem ele, um nome com a data
function nomeDoArquivo(resposta: Response, formato: FormatoDoArquivo): string {
  const cabecalho = resposta.headers.get("Content-Disposition") ?? "";
  const m = /filename\*?=(?:UTF-8'')?"?([^";]+)"?/i.exec(cabecalho);
  if (m?.[1] !== undefined) return decodeURIComponent(m[1]);
  return `calculo-${new Date().toISOString().slice(0, 10)}.${formato}`;
}

export function useBaixarArquivoDoCalculo() {
  return useMutation<void, ErroDoArquivo, { id: string; formato: FormatoDoArquivo }>({
    mutationFn: async ({ id, formato }) => {
      const { data, response } = await cliente.GET("/v1/calculos/{id}/arquivo", {
        params: { path: { id }, query: { formato } },
        parseAs: "blob",
      });
      if (!response.ok || data === undefined) {
        throw new ErroDoArquivo(mensagemDoArquivo(response.status, formato));
      }
      salvar(data, nomeDoArquivo(response, formato));
    },
  });
}

type PedidoDeAnexo = { id: string; formato: FormatoDoArquivo; chave: string };

export function useAnexarCalculo() {
  return useMutation<{ nome: string }, ErroDoArquivo, PedidoDeAnexo>({
    mutationFn: async ({ id, formato, chave }) => {
      const { data, response } = await cliente.POST("/v1/calculos/{id}/anexar", {
        params: { path: { id }, header: { "Idempotency-Key": chave } },
        body: { formato },
      });
      if (data !== undefined) return data;
      if (response.status === 422) {
        throw new ErroDoArquivo("Este cálculo não está ligado a processo nem a cliente.");
      }
      throw new ErroDoArquivo(mensagemDoArquivo(response.status, formato));
    },
  });
}
