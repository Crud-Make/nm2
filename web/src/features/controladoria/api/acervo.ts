import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";

// acervo importado (Drive, ClickUp) na pasta do cliente: buscar, vincular e soltar sem novo upload
export function useBuscarAcervo(pastaId: string, termo: string, ativo: boolean) {
  return useQuery({
    queryKey: ["controladoria", "acervo", pastaId, termo],
    enabled: ativo,
    placeholderData: keepPreviousData,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes/{id}/acervo", {
          params: { path: { id: pastaId }, query: { q: termo } },
        }),
        "buscar no acervo",
      ).itens,
  });
}

function useAtualizarPasta() {
  const qc = useQueryClient();
  return () => void qc.invalidateQueries({ queryKey: ["controladoria"] });
}

export function useVincularAcervo(pastaId: string) {
  const atualizar = useAtualizarPasta();
  return useMutation({
    mutationFn: async (v: { fonteId: string; processoId: string | null }) => {
      const { response, error } = await cliente.PUT("/v1/clientes/{id}/acervo/{fid}", {
        params: { path: { id: pastaId, fid: v.fonteId } },
        body: { processoId: v.processoId },
      });
      if (!response.ok) throw new ErroDaApi(response.status, error?.title, "vincular do acervo");
    },
    onSuccess: atualizar,
  });
}

export function useDesvincularAcervo(pastaId: string) {
  const atualizar = useAtualizarPasta();
  return useMutation({
    mutationFn: async (fonteId: string) => {
      const { response, error } = await cliente.DELETE("/v1/clientes/{id}/acervo/{fid}", {
        params: { path: { id: pastaId, fid: fonteId } },
      });
      if (!response.ok) throw new ErroDaApi(response.status, error?.title, "desvincular do acervo");
    },
    onSuccess: atualizar,
  });
}
