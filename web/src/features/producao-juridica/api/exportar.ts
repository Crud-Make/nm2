import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

export type Formato = "docx" | "pdf";

function nomeDoArquivo(nome: string, formato: Formato): string {
  return `${nome.replace(/[\\/:*?"<>|]/g, "").trim() || "documento"}.${formato}`;
}

function salvarArquivo(arquivo: Blob, nome: string) {
  const url = URL.createObjectURL(arquivo);
  const link = document.createElement("a");
  link.href = url;
  link.download = nome;
  link.click();
  // o navegador precisa do endereço até começar a baixar
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

async function buscar(id: string, formato: Formato): Promise<Blob> {
  const params = { path: { id } };
  const resultado =
    formato === "docx"
      ? await cliente.GET("/v1/documentos-producao/{id}/docx", { params, parseAs: "blob" })
      : await cliente.GET("/v1/documentos-producao/{id}/pdf", { params, parseAs: "blob" });
  return exigir(resultado, `baixar ${formato}`);
}

export function useBaixarDocumento() {
  return useMutation({
    mutationFn: async (e: { id: string; nome: string; formato: Formato }) =>
      salvarArquivo(await buscar(e.id, e.formato), nomeDoArquivo(e.nome, e.formato)),
  });
}
