import {
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

import { chaves } from "./chaves";
import { perfilSumiu } from "./perfis";

type Pagina =
  paths["/v1/minutas"]["get"]["responses"]["200"]["content"]["application/json"];
export type Minuta = Pagina["itens"][number];
export type PedidoDeMinuta =
  paths["/v1/minutas"]["post"]["requestBody"]["content"]["application/json"];

export type Modo = components["schemas"]["ModoMinuta"];
export type Aderencia = components["schemas"]["AderenciaModelo"];

const INTERVALO_GERANDO_MS = 4000;

// enquanto alguma minuta estiver gerando, a lista relê sozinha
export function useMinutas(contatoId?: string) {
  return useInfiniteQuery({
    queryKey: chaves.minutas(contatoId),
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/minutas", {
          params: { query: { contatoId, cursor: pageParam } },
        }),
        "listar minutas",
      ),
    getNextPageParam: (pagina) => pagina.proximoCursor ?? undefined,
    refetchInterval: (consulta) =>
      consulta.state.data?.pages.some((p) =>
        p.itens.some((m) => m.estado === "gerando"),
      )
        ? INTERVALO_GERANDO_MS
        : false,
  });
}

function useInvalidarMinutas() {
  const queryClient = useQueryClient();
  return () =>
    Promise.all(
      (["minutas", "minuta", "lote"] as const).map((parte) =>
        queryClient.invalidateQueries({ queryKey: ["minutonm", parte] }),
      ),
    );
}

// perfil apagado em outra aba: relê os perfis para o seletor voltar a "Sem perfil"
export function useGerarMinuta() {
  const invalidar = useInvalidarMinutas();
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: PedidoDeMinuta) =>
      exigir(await cliente.POST("/v1/minutas", { body }), "gerar minuta"),
    onSuccess: invalidar,
    onError: (erro) => {
      if (perfilSumiu(erro))
        void queryClient.invalidateQueries({ queryKey: chaves.perfis });
    },
  });
}

export function useTentarDeNovo() {
  const invalidar = useInvalidarMinutas();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/minutas/{id}/tentar-de-novo", {
          params: { path: { id } },
        }),
        "tentar de novo",
      ),
    onSuccess: invalidar,
  });
}

export function useDescartarMinuta() {
  const invalidar = useInvalidarMinutas();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/minutas/{id}/descartar", {
          params: { path: { id } },
        }),
        "descartar minuta",
      ),
    onSuccess: invalidar,
  });
}

// a minuta recém-pedida: relê enquanto gera, para mostrar a etapa
export function useMinuta(id: string) {
  return useQuery({
    queryKey: chaves.minuta(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/minutas/{id}", { params: { path: { id } } }),
        "ler minuta",
      ),
    refetchInterval: (consulta) =>
      consulta.state.data?.estado === "gerando" ? INTERVALO_GERANDO_MS : false,
  });
}

// apaga a minuta, as versões e os PDFs que só ela usa; 409 quando é molde de lote
export function useApagarMinuta() {
  const invalidar = useInvalidarMinutas();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/minutas/{id}", {
        params: { path: { id } },
      });
      if (!response.ok)
        throw new ErroDaApi(response.status, undefined, "apagar minuta");
    },
    onSuccess: invalidar,
  });
}
