import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Lista = paths["/v1/comprovantes"]["get"]["responses"]["200"]["content"]["application/json"];
export type Comprovante = Lista["itens"][number];

const raiz = ["financeiro", "comprovantes"] as const;

// os novos, do mais recente, com a sugestão recalculada pelo servidor (spec 038, item 25)
export function useComprovantesAConfirmar() {
  return useQuery({
    queryKey: [...raiz, "novo"] as const,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/comprovantes", { params: { query: { situacao: "novo" } } }),
        "listar comprovantes",
      ).itens,
  });
}

// a imagem vem pela sessão, sem link público; vira URL local só enquanto a tela está aberta
export function useImagemDoComprovante(id: string, ativa: boolean) {
  return useQuery({
    queryKey: [...raiz, "imagem", id] as const,
    enabled: ativa,
    staleTime: Infinity,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/comprovantes/{id}/imagem", {
          params: { path: { id } },
          parseAs: "blob",
        }),
        "abrir a imagem do comprovante",
      ),
  });
}

// parcelas abertas do mesmo contato, para trocar a sugerida
export function useParcelasDoContato(contatoId: string, ativa: boolean) {
  return useQuery({
    queryKey: ["honorarios", "contato", contatoId] as const,
    enabled: ativa,
    queryFn: async () => {
      const pagina = exigir(
        await cliente.GET("/v1/honorarios", { params: { query: { contato: contatoId } } }),
        "listar parcelas do cliente",
      );
      return pagina.itens.flatMap((h) =>
        h.situacao === "ativo"
          ? h.parcelas
              .filter((p) => p.situacao === "aberta")
              .map((p) => ({ ...p, descricao: h.descricao }))
          : [],
      );
    },
  });
}

function useInvalidar() {
  const queryClient = useQueryClient();
  return async () => {
    await Promise.all([
      queryClient.invalidateQueries({ queryKey: raiz }),
      queryClient.invalidateQueries({ queryKey: ["honorarios"] }),
      queryClient.invalidateQueries({ queryKey: ["financeiro", "painel"] }),
    ]);
  };
}

// dinheiro só se move por pessoa: confirmar baixa a parcela escolhida ou a sugerida (item 26)
export function useConfirmarComprovante() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async (v: { id: string; parcelaId?: string }) =>
      exigir(
        await cliente.POST("/v1/comprovantes/{id}/confirmar", {
          params: { path: { id: v.id } },
          body: v.parcelaId === undefined ? {} : { parcelaId: v.parcelaId },
        }),
        "confirmar o comprovante",
      ),
    onSuccess: invalidar,
  });
}

export function useDescartarComprovante() {
  const invalidar = useInvalidar();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/comprovantes/{id}/descartar", { params: { path: { id } } }),
        "descartar o comprovante",
      ),
    onSuccess: invalidar,
  });
}
