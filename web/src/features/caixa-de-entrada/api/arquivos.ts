import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";

export type AbaDeArquivos = "arquivo" | "link" | "documento";

async function listar(id: string, tipo: AbaDeArquivos) {
  const resultado = await cliente.GET("/v1/conversas/{id}/arquivos", {
    params: { path: { id }, query: { tipo } },
  });
  return exigir(resultado, "ler arquivos").itens;
}

export function useArquivosDaConversa(id: string, tipo: AbaDeArquivos) {
  return useQuery({
    queryKey: [...chaves.conversa(id), "arquivos", tipo] as const,
    queryFn: () => listar(id, tipo),
  });
}
