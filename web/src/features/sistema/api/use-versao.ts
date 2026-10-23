import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";

async function buscarVersao(): Promise<string> {
  const { data, response } = await cliente.GET("/version", { parseAs: "text" });
  if (!response.ok) {
    throw new Error(`consultar versao: status ${response.status}`);
  }
  // corpo vazio chega como undefined no openapi-fetch
  return data ?? "";
}

export function useVersao() {
  return useQuery({ queryKey: ["versao"], queryFn: buscarVersao });
}
