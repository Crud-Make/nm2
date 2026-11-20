import { useInfiniteQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { operations } from "@/api/esquema";

type Pagina = operations["listarContatos"]["responses"][200]["content"]["application/json"];
export type ContatoDaLista = Pagina["itens"][number];

// "a" ou "()" não buscam: o servidor recusa com 400 (spec 060, item 5)
export function termoUtil(busca: string): string | undefined {
  const termo = busca.trim();
  return termo.replace(/[^\p{L}\p{N}]/gu, "").length >= 2 ? termo : undefined;
}

export function useContatos(busca: string | undefined) {
  return useInfiniteQuery({
    queryKey: ["contatos", "lista", busca ?? ""] as const,
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/contatos/lista", {
          params: { query: { busca, cursor: pageParam === "" ? undefined : pageParam } },
        }),
        "listar contatos",
      ),
    initialPageParam: "",
    getNextPageParam: (pagina) => pagina.proximo,
  });
}
