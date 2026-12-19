import {
  keepPreviousData,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";
import { estiloDaArea, type Area } from "../estilos";

export type FiltrosDaCarteira = NonNullable<
  paths["/v1/clientes"]["get"]["parameters"]["query"]
>;
export type NovaPasta =
  paths["/v1/clientes"]["post"]["requestBody"]["content"]["application/json"];
export type PastaDaCarteira =
  paths["/v1/clientes"]["get"]["responses"]["200"]["content"]["application/json"]["itens"][number];

// os três recortes dos cartões do topo (spec 087)
export type Foco = Extract<
  NonNullable<FiltrosDaCarteira["foco"]>,
  "finalizadas" | "documentos" | "atencao"
>;
export type Ordem = NonNullable<FiltrosDaCarteira["ordem"]>;
export type Resumo =
  paths["/v1/clientes/resumo"]["get"]["responses"]["200"]["content"]["application/json"];

export const POR_PAGINA = 12;

const chaves = {
  raiz: ["controladoria"] as const,
  carteira: (filtros: FiltrosDaCarteira) =>
    ["controladoria", "carteira", filtros] as const,
  resumo: ["controladoria", "resumo"] as const,
  equipe: ["controladoria", "equipe"] as const,
};

export function useCarteira(filtros: FiltrosDaCarteira) {
  return useQuery({
    queryKey: chaves.carteira(filtros),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes", {
          params: { query: { ...filtros, porPagina: POR_PAGINA } },
        }),
        "listar clientes",
      ),
    placeholderData: keepPreviousData,
  });
}

export function useResumo() {
  return useQuery({
    queryKey: chaves.resumo,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/clientes/resumo"), "resumo dos clientes"),
  });
}

export function useEquipe() {
  return useQuery({
    queryKey: chaves.equipe,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/usuarios"), "listar equipe").itens,
  });
}

// a mesma chave em cada tentativa: repetir não cria outra pasta (cenário 43)
export function useCriarPasta() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ pasta, chave }: { pasta: NovaPasta; chave: string }) =>
      exigir(
        await cliente.POST("/v1/clientes", {
          body: pasta,
          params: { header: { "Idempotency-Key": chave } },
        }),
        "criar pasta",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}

export function useArquivarPasta() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/clientes/{id}", {
        params: { path: { id } },
      });
      if (!response.ok)
        throw new ErroDaApi(response.status, undefined, "arquivar pasta");
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}

// apaga de vez; com recebimentos a API recusa com 409
export function useApagarPasta() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/clientes/{id}/definitivo", {
        params: { path: { id } },
      });
      if (!response.ok)
        throw new ErroDaApi(response.status, undefined, "apagar pasta");
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}

// áreas ligadas do escritório (listas da plataforma), na ordem que o admin deixou
export function useAreas() {
  return useQuery({
    queryKey: ["controladoria", "areas"],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/listas/{tipo}", {
          params: { path: { tipo: "area_direito" } },
        }),
        "ler áreas",
      ).filter((o) => o.ativa),
  });
}

// rótulo da área pela lista do escritório; o mapa fixo e a chave ficam de reserva (carregando ou opção apagada)
export function useRotuloDaArea(): (chave: Area) => string {
  const { data = [] } = useAreas();
  return (chave) =>
    data.find((o) => o.chave === chave)?.rotulo ?? estiloDaArea(chave).rotulo;
}
