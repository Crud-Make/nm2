import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { semCorpo, useReler, type Corpo } from "./comum";

export type Lancamento = components["schemas"]["LancamentoTempo"];
export type Cronometro = components["schemas"]["Cronometro"];
export type TempoDaTarefa = components["schemas"]["TempoDaTarefa"];
export type NovoLancamento = Corpo<"/v1/tarefas/{id}/tempo", "post">;
export type EdicaoDoLancamento = Corpo<"/v1/clicknm/tempo/{id}", "patch">;

// o 422 do lançamento diz no detail qual campo recusou (duracao, fim, notas, tags, usuarioId)
export class ErroDoTempo extends ErroDaApi {
  readonly campo: string | undefined;

  constructor(status: number, titulo: string | undefined, campo: string | undefined, op: string) {
    super(status, titulo, op);
    this.campo = campo;
  }
}

function texto(erro: unknown, chave: "title" | "detail"): string | undefined {
  if (typeof erro !== "object" || erro === null || !(chave in erro)) return undefined;
  const v: unknown = Reflect.get(erro, chave);
  return typeof v === "string" ? v : undefined;
}

function exigirTempo<T>(r: { data?: T; error?: unknown; response: Response }, op: string): T {
  if (r.response.status === 422) {
    throw new ErroDoTempo(422, texto(r.error, "title"), texto(r.error, "detail"), op);
  }
  return exigir(r, op);
}

// o meu cronômetro ativo; 204 = nenhum (vira null)
export function useCronometro() {
  return useQuery({
    queryKey: chaves.cronometro,
    queryFn: async (): Promise<Cronometro | null> => {
      const r = await cliente.GET("/v1/clicknm/cronometro");
      if (r.response.status === 204) return null;
      return exigir(r, "ver o cronômetro");
    },
  });
}

// iniciar ou parar mexe na faixa do topo, na ficha e na folha: relê tudo do ClickNM
export function useIniciarCronometro(tarefaId: string) {
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.POST("/v1/tarefas/{id}/cronometro", { params: { path: { id: tarefaId } } }),
        "iniciar o cronômetro",
      ),
    onSettled: useReler(),
  });
}

export function usePararCronometro() {
  return useMutation({
    mutationFn: async () =>
      exigir(await cliente.POST("/v1/clicknm/cronometro/parar"), "parar o cronômetro"),
    onSettled: useReler(),
  });
}

export function useLancamentos(tarefaId: string) {
  return useQuery({
    queryKey: chaves.tempo(tarefaId),
    queryFn: async () => {
      const params = { path: { id: tarefaId } };
      return exigir(await cliente.GET("/v1/tarefas/{id}/tempo", { params }), "ver o tempo").itens;
    },
  });
}

export function useLancarTempo(tarefaId: string) {
  return useMutation({
    mutationFn: async (p: { corpo: NovoLancamento; chave: string }) => {
      const params = { path: { id: tarefaId }, header: { "Idempotency-Key": p.chave } };
      const r = await cliente.POST("/v1/tarefas/{id}/tempo", { params, body: p.corpo });
      return exigirTempo(r, "lançar tempo");
    },
    onSuccess: useReler(),
  });
}

export function useEditarLancamento() {
  return useMutation({
    mutationFn: async (p: { id: string; mudanca: EdicaoDoLancamento }) => {
      const params = { path: { id: p.id } };
      const r = await cliente.PATCH("/v1/clicknm/tempo/{id}", { params, body: p.mudanca });
      return exigirTempo(r, "editar o lançamento");
    },
    onSuccess: useReler(),
  });
}

export function useApagarLancamento() {
  return useMutation({
    mutationFn: async (id: string) =>
      semCorpo(
        await cliente.DELETE("/v1/clicknm/tempo/{id}", { params: { path: { id } } }),
        "apagar o lançamento",
      ),
    onSuccess: useReler(),
  });
}

export function useGravarEstimativas(tarefaId: string) {
  return useMutation({
    mutationFn: async (itens: { usuarioId: string; minutos: number }[]) =>
      exigir(
        await cliente.PUT("/v1/tarefas/{id}/estimativas", {
          params: { path: { id: tarefaId } },
          body: { itens },
        }),
        "gravar as estimativas",
      ),
    onSuccess: useReler(),
  });
}

export interface FiltroDaFolha {
  usuarioId?: string;
  semana?: string;
}

export function useFolha(filtro: FiltroDaFolha) {
  return useQuery({
    queryKey: chaves.folha(filtro),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clicknm/folha", { params: { query: filtro } }),
        "ver a folha de horas",
      ),
  });
}

// o nome vem do Content-Disposition; sem ele, folha-de-horas-<segunda>.csv
export function useExportarFolha() {
  return useMutation({
    mutationFn: async (filtro: FiltroDaFolha & { semana: string }) => {
      const { data, response } = await cliente.GET("/v1/clicknm/folha.csv", {
        params: { query: filtro },
        parseAs: "blob",
      });
      if (!response.ok || data === undefined) {
        throw new ErroDaApi(response.status, undefined, "exportar a folha");
      }
      const cabecalho = response.headers.get("Content-Disposition") ?? "";
      const nome = /filename="?([^";]+)"?/i.exec(cabecalho)?.[1];
      return { arquivo: data, nome: nome ?? `folha-de-horas-${filtro.semana}.csv` };
    },
  });
}
