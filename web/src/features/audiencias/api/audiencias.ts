import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";
import { TIPOS, type AudienciaDaLista, type TipoAudiencia } from "../rotulos";

type Consulta = NonNullable<paths["/v1/audiencias"]["get"]["parameters"]["query"]>;
export type FiltrosDaApi = Pick<
  Consulta,
  "tipo" | "status" | "advogado" | "proximas" | "pendencias" | "busca" | "de" | "ate"
>;
export type NovaAudiencia =
  paths["/v1/audiencias"]["post"]["requestBody"]["content"]["application/json"];
export type EdicaoDaAudiencia =
  paths["/v1/audiencias/{id}"]["patch"]["requestBody"]["content"]["application/json"];

export const chaves = {
  raiz: ["audiencias"] as const,
  lista: (filtros: FiltrosDaApi) => ["audiencias", "lista", filtros] as const,
  proxima: ["audiencias", "proxima"] as const,
  numeros: (mes: string) => ["audiencias", "numeros", mes] as const,
  detalhe: (id: string) => ["audiencias", "detalhe", id] as const,
  equipe: ["audiencias", "equipe"] as const,
  clientes: (busca: string) => ["audiencias", "clientes", busca] as const,
};

// a API devolve no máximo 50 por página; a agenda precisa de todas para nenhuma audiência ficar de fora
async function listarTodas(filtros: FiltrosDaApi, signal: AbortSignal) {
  const porId = new Map<string, AudienciaDaLista>();
  for (let pagina = 1; ; pagina++) {
    const lida = exigir(
      await cliente.GET("/v1/audiencias", {
        params: { query: { ...filtros, pagina, porPagina: 50 } },
        signal,
      }),
      "listar audiências",
    );
    for (const a of lida.itens) porId.set(a.id, a);
    if (pagina * lida.porPagina >= lida.total) return { itens: [...porId.values()] };
  }
}

export function useAudiencias(filtros: FiltrosDaApi) {
  return useQuery({
    queryKey: chaves.lista(filtros),
    queryFn: ({ signal }) => listarTodas(filtros, signal),
    placeholderData: keepPreviousData,
  });
}

// a próxima agendada, para a semana vazia apontar para ela
export function useProximaAudiencia() {
  return useQuery({
    queryKey: chaves.proxima,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/audiencias", {
          params: { query: { proximas: true, porPagina: 1 } },
        }),
        "listar audiências",
      ),
    select: (pagina) => pagina.itens[0],
  });
}

export function useAudiencia(id: string) {
  return useQuery({
    queryKey: chaves.detalhe(id),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/audiencias/{id}", { params: { path: { id } } }),
        "ver audiência",
      ),
  });
}

export function useEquipe() {
  return useQuery({
    queryKey: chaves.equipe,
    queryFn: async () => exigir(await cliente.GET("/v1/usuarios"), "listar equipe"),
    select: (resposta) => resposta.itens,
  });
}

export function useClientes(busca: string) {
  return useQuery({
    queryKey: chaves.clientes(busca),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes", {
          params: {
            query: { busca: busca === "" ? undefined : busca, porPagina: 8 },
          },
        }),
        "buscar clientes",
      ),
    select: (pagina) => pagina.itens,
    placeholderData: keepPreviousData,
  });
}

// a mesma chave numa nova tentativa devolve a mesma audiência (spec 033, cenário 32)
export function useCadastrarAudiencia() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ nova, chave }: { nova: NovaAudiencia; chave: string }) =>
      exigir(
        await cliente.POST("/v1/audiencias", {
          body: nova,
          params: { header: { "Idempotency-Key": chave } },
        }),
        "cadastrar audiência",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}

export function useEditarAudiencia(id: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (edicao: EdicaoDaAudiencia) =>
      exigir(
        await cliente.PATCH("/v1/audiencias/{id}", {
          params: { path: { id } },
          body: edicao,
        }),
        "editar audiência",
      ),
    onSuccess: (audiencia) => {
      queryClient.setQueryData(chaves.detalhe(id), audiencia);
      void queryClient.invalidateQueries({ queryKey: chaves.raiz });
    },
  });
}

// tipos de audiência ligados do escritório (listas da plataforma), na ordem que o admin deixou
export function useTiposDeAudiencia() {
  return useQuery({
    queryKey: ["audiencias", "tipos"],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/listas/{tipo}", {
          params: { path: { tipo: "tipo_audiencia" } },
        }),
        "ler tipos de audiência",
      ).filter((o) => o.ativa),
  });
}

// rótulo do tipo pela lista do escritório; o mapa fixo e a chave ficam de reserva (carregando ou opção apagada)
export function useRotuloDoTipo(): (chave: TipoAudiencia) => string {
  const { data = [] } = useTiposDeAudiencia();
  return (chave) => data.find((o) => o.chave === chave)?.rotulo ?? TIPOS[chave] ?? chave;
}

// spec 080, item 4: o título livre; sem ele, "<Tipo> · <Cliente>" (o cliente nunca é o título sozinho)
export function useTituloDa(): (a: AudienciaDaLista) => string {
  const tipo = useRotuloDoTipo();
  return (a) => {
    const titulo = a.titulo?.trim() ?? "";
    return titulo === "" ? `${tipo(a.tipo)} · ${a.cliente.nome}` : titulo;
  };
}
