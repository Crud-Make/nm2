import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type ModeloBarema = components["schemas"]["ModeloBarema"];
export type CorpoModelo = components["schemas"]["CorpoModeloBarema"];
export type BaremaDaPasta = components["schemas"]["BaremaCliente"];
export type ItemBarema = components["schemas"]["ItemBarema"];

const chaves = {
  modelos: ["controladoria", "modelos-barema"] as const,
  pasta: (id: string) => ["controladoria", "barema", id] as const,
};

// a lista da carteira mostra recebidos/total: marcar ou atribuir a redesenha (cenário 28)
function useRedesenhar(pastaId: string) {
  const queryClient = useQueryClient();
  return () => {
    void queryClient.invalidateQueries({ queryKey: chaves.pasta(pastaId) });
    void queryClient.invalidateQueries({
      queryKey: ["controladoria", "carteira"],
    });
    void queryClient.invalidateQueries({
      queryKey: ["controladoria", "resumo"],
    });
  };
}

export function useModelosBarema() {
  return useQuery({
    queryKey: chaves.modelos,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/modelos-barema"),
        "listar modelos de barema",
      ).modelos,
  });
}

export function useBaremaDaPasta(pastaId: string) {
  return useQuery({
    queryKey: chaves.pasta(pastaId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes/{id}/barema", {
          params: { path: { id: pastaId } },
        }),
        "ver barema",
      ),
  });
}

export function useAtribuirBarema(pastaId: string) {
  const redesenhar = useRedesenhar(pastaId);
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (modeloId: string) =>
      exigir(
        await cliente.POST("/v1/clientes/{id}/barema", {
          params: {
            path: { id: pastaId },
            header: { "Idempotency-Key": crypto.randomUUID() },
          },
          body: { modeloId },
        }),
        "atribuir barema",
      ),
    onSuccess: (barema) => {
      queryClient.setQueryData(chaves.pasta(pastaId), barema);
      redesenhar();
    },
  });
}

export function useMarcarItem(pastaId: string) {
  const redesenhar = useRedesenhar(pastaId);
  return useMutation({
    mutationFn: async ({ id, status }: Pick<ItemBarema, "id" | "status">) => {
      const { response, error } = await cliente.PATCH("/v1/itens-barema/{id}", {
        params: {
          path: { id },
          header: { "Idempotency-Key": crypto.randomUUID() },
        },
        body: { status },
      });
      if (!response.ok)
        throw new ErroDaApi(response.status, error?.title, "marcar item");
    },
    onSuccess: redesenhar,
  });
}

function useMexerNoModelo<T>(fazer: (v: T) => Promise<unknown>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: fazer,
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: chaves.modelos }),
  });
}

const chave = () => ({ "Idempotency-Key": crypto.randomUUID() });

export const useCriarModelo = () =>
  useMexerNoModelo(async (corpo: CorpoModelo) =>
    exigir(
      await cliente.POST("/v1/modelos-barema", {
        params: { header: chave() },
        body: corpo,
      }),
      "criar modelo",
    ),
  );

// adicionar ou remover item troca o modelo inteiro (contrato: PATCH com o corpo todo)
export const useEditarModelo = () =>
  useMexerNoModelo(async ({ id, corpo }: { id: string; corpo: CorpoModelo }) =>
    exigir(
      await cliente.PATCH("/v1/modelos-barema/{id}", {
        params: { path: { id }, header: chave() },
        body: corpo,
      }),
      "editar modelo",
    ),
  );

export const useApagarModelo = () =>
  useMexerNoModelo(async (id: string) => {
    const { response, error } = await cliente.DELETE(
      "/v1/modelos-barema/{id}",
      {
        params: { path: { id }, header: chave() },
      },
    );
    if (!response.ok)
      throw new ErroDaApi(response.status, error?.title, "apagar modelo");
  });

export function corpoDe(m: ModeloBarema, itens: string[]): CorpoModelo {
  return { nome: m.nome, area: m.area, tipoDemanda: m.tipoDemanda, itens };
}
