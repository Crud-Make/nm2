import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { semCorpo, type Corpo } from "./comum";

export type ComentarioDoPainel = components["schemas"]["ComentarioPainel"];
export type NovoComentarioDoPainel = Corpo<"/v1/clicknm/visualizacoes/{id}/comentarios", "post">;

// o servidor devolve até 50 por vez; uma página cheia pode ter mais antes dela
const POR_PAGINA = 50;

async function lerComentarios(visId: string, antesDe: string | undefined) {
  const r = await cliente.GET("/v1/clicknm/visualizacoes/{id}/comentarios", {
    params: { path: { id: visId }, query: { antesDe } },
  });
  return exigir(r, "ver a discussão do painel").itens;
}

// do mais novo para o mais velho; "carregar mais" pede os antes do mais antigo já visto
export function useComentariosDoPainel(visId: string) {
  return useInfiniteQuery({
    queryKey: chaves.comentariosDoPainel(visId),
    queryFn: ({ pageParam }) => lerComentarios(visId, pageParam),
    initialPageParam: undefined as string | undefined,
    getNextPageParam: (ultima) => (ultima.length < POR_PAGINA ? undefined : ultima.at(-1)?.id),
  });
}

function useRecarregar(visId: string) {
  const qc = useQueryClient();
  return () => qc.invalidateQueries({ queryKey: chaves.comentariosDoPainel(visId) });
}

// o mesmo rascunho reenviado depois de falha leva a mesma chave: o servidor não duplica
export function useComentarNoPainel(visId: string) {
  const recarregar = useRecarregar(visId);
  return useMutation({
    mutationFn: async (p: { corpo: NovoComentarioDoPainel; chave: string }) => {
      const params = { path: { id: visId }, header: { "Idempotency-Key": p.chave } };
      const r = await cliente.POST("/v1/clicknm/visualizacoes/{id}/comentarios", {
        params,
        body: p.corpo,
      });
      return exigir(r, "comentar no painel");
    },
    onSuccess: recarregar,
  });
}

export function useEditarComentarioDoPainel(visId: string) {
  const recarregar = useRecarregar(visId);
  return useMutation({
    mutationFn: async (p: { id: string; texto: string }) => {
      const r = await cliente.PATCH("/v1/clicknm/comentarios-painel/{id}", {
        params: { path: { id: p.id } },
        body: { texto: p.texto },
      });
      return exigir(r, "editar o comentário");
    },
    onSuccess: recarregar,
  });
}

export function useApagarComentarioDoPainel(visId: string) {
  const recarregar = useRecarregar(visId);
  return useMutation({
    mutationFn: async (id: string) =>
      semCorpo(
        await cliente.DELETE("/v1/clicknm/comentarios-painel/{id}", {
          params: { path: { id } },
        }),
        "apagar o comentário",
      ),
    onSuccess: recarregar,
  });
}
