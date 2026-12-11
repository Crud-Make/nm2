import {
  keepPreviousData,
  useInfiniteQuery,
  useMutation,
  useQuery,
  useQueryClient,
} from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import type { Periodo } from "../busca";
import type { Situacao } from "../tipos";

export interface FiltrosDaLista {
  situacao?: Situacao;
  parado?: boolean;
  semCliente?: boolean;
  busca?: string;
}

type NovoProcesso = paths["/v1/processos"]["post"]["requestBody"]["content"]["application/json"];
type Edicao = paths["/v1/processos/{id}"]["patch"]["requestBody"]["content"]["application/json"];

export const chaves = {
  raiz: ["processos"] as const,
  lista: (filtros: FiltrosDaLista) => ["processos", "lista", filtros] as const,
  ficha: (id: string) => ["processos", "ficha", id] as const,
  painel: (periodo: string) => ["processos", "painel", periodo] as const,
  prazos: ["processos", "prazos"] as const,
  jurimetria: (filtro: FiltroJurimetria) => ["processos", "jurimetria", filtro] as const,
  contatos: (busca: string) => ["processos", "contatos", busca] as const,
};

export function useProcessos(filtros: FiltrosDaLista) {
  return useInfiniteQuery({
    queryKey: chaves.lista(filtros),
    queryFn: async ({ pageParam }) =>
      exigir(
        await cliente.GET("/v1/processos", {
          params: {
            query: {
              situacao: filtros.situacao,
              parado: filtros.parado === true ? true : undefined,
              semCliente: filtros.semCliente === true ? true : undefined,
              busca: filtros.busca === "" ? undefined : filtros.busca,
              depois: pageParam === "" ? undefined : pageParam,
            },
          },
        }),
        "listar processos",
      ),
    initialPageParam: "",
    getNextPageParam: (pagina) => pagina.proximo,
    placeholderData: keepPreviousData,
  });
}

export function useFicha(id: string) {
  return useQuery({
    queryKey: chaves.ficha(id),
    queryFn: async () =>
      exigir(await cliente.GET("/v1/processos/{id}", { params: { path: { id } } }), "ver processo"),
  });
}

// 200 = o número já estava cadastrado e o servidor devolve o existente (cenário 1)
export function useCadastrar() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (novo: NovoProcesso) => {
      const resultado = await cliente.POST("/v1/processos", { body: novo });
      const processo = exigir(resultado, "cadastrar processo");
      return { processo, jaExistia: resultado.response.status === 200 };
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}

export function useEditar(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (edicao: Edicao) =>
      exigir(
        await cliente.PATCH("/v1/processos/{id}", { params: { path: { id } }, body: edicao }),
        "editar processo",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}

export function useLigar(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (contatoId: string) =>
      exigir(
        await cliente.PUT("/v1/processos/{id}/contato", {
          params: { path: { id } },
          body: { contatoId },
        }),
        "ligar processo ao cliente",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}

export function useContatos(busca: string) {
  return useQuery({
    queryKey: chaves.contatos(busca),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/contatos", { params: { query: { busca } } }),
        "buscar contatos",
      ),
    enabled: busca.length >= 2,
  });
}

export function usePainel(periodo: Periodo) {
  return useQuery({
    queryKey: chaves.painel(periodo),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/processos/painel", { params: { query: { periodo } } }),
        "ler painel",
      ),
  });
}

export type FiltroJurimetria = NonNullable<
  paths["/v1/processos/jurimetria"]["get"]["parameters"]["query"]
>;

export function useJurimetria(filtro: FiltroJurimetria) {
  return useQuery({
    queryKey: chaves.jurimetria(filtro),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/processos/jurimetria", { params: { query: filtro } }),
        "ler jurimetria",
      ),
    placeholderData: keepPreviousData,
  });
}

export function usePrazosEmAberto() {
  return useQuery({
    queryKey: chaves.prazos,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/processos/prazos"), "listar prazos em aberto"),
  });
}
