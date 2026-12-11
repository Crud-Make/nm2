import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

export type ArtigoLegislacao = components["schemas"]["ArtigoLegislacao"];
export type ArtigoEscolhido = components["schemas"]["ArtigoEscolhido"];

// o pedido aceita até 30 artigos no contexto
export const MAXIMO_DE_ARTIGOS = 30;

export const mesmoArtigo = (a: ArtigoEscolhido, b: ArtigoEscolhido) =>
  a.norma === b.norma && a.numero === b.numero;

// normas já carregadas no acervo, para o filtro da busca
export function useNormas() {
  return useQuery({
    queryKey: chaves.normas,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/legislacao/normas"),
        "listar normas",
      ).itens.filter((n) => n.carregadaEm !== undefined),
  });
}

// a busca só parte com 2 letras ou mais (abaixo disso o back responde 400)
export function useBuscarArtigos(busca: string, norma: string) {
  const q = busca.trim();
  return useQuery({
    queryKey: chaves.artigos(q, norma),
    enabled: q.length >= 2,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/legislacao/busca", {
          params: { query: norma === "" ? { q } : { q, norma } },
        }),
        "buscar artigos",
      ).itens,
  });
}
