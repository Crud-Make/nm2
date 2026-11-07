import { queryOptions, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import { chaves } from "./chaves";
import { ROTA_DO_DONO, type DonoTipo } from "./tipos";

type RotaDoStatus = paths["/v1/clicknm/{donoTipo}/{id}/status"];
export type PedidoDeStatus = RotaDoStatus["put"]["requestBody"]["content"]["application/json"];
export type ItemDoMapa = NonNullable<PedidoDeStatus["mapa"]>[number];

// o 422 do mapa traz, além do title, os status com tarefa que ficaram sem destino (agente-back)
export class ErroDoStatus extends ErroDaApi {
  readonly faltam: string[];

  constructor(status: number, titulo: string | undefined, faltam: string[]) {
    super(status, titulo, "gravar status");
    this.faltam = faltam;
  }
}

function campo(corpo: unknown, nome: string): unknown {
  return typeof corpo === "object" && corpo !== null ? Reflect.get(corpo, nome) : undefined;
}

export function erroDoStatus(status: number, corpo: unknown): ErroDoStatus {
  const titulo = campo(corpo, "title");
  const faltam = campo(corpo, "faltam");
  const ids = Array.isArray(faltam) ? faltam.filter((id) => typeof id === "string") : [];
  return new ErroDoStatus(status, typeof titulo === "string" ? titulo : undefined, ids);
}

export function useStatusDoNo(donoTipo: DonoTipo, id: string | undefined) {
  return useQuery(statusDoNo(donoTipo, id));
}

// também para juntar os status das listas de um espaço, pasta ou do escritório (055-D)
export function statusDoNo(donoTipo: DonoTipo, id: string | undefined) {
  return queryOptions({
    queryKey: chaves.status(donoTipo, id ?? ""),
    enabled: id !== undefined,
    queryFn: async () => {
      const path = { donoTipo: ROTA_DO_DONO[donoTipo], id: id ?? "" };
      return exigir(
        await cliente.GET("/v1/clicknm/{donoTipo}/{id}/status", { params: { path } }),
        "ver status",
      );
    },
  });
}

async function gravar({
  donoTipo,
  id,
  pedido,
}: {
  donoTipo: DonoTipo;
  id: string;
  pedido: PedidoDeStatus;
}) {
  const { data, error, response } = await cliente.PUT("/v1/clicknm/{donoTipo}/{id}/status", {
    params: {
      path: { donoTipo: ROTA_DO_DONO[donoTipo], id },
      header: { "Idempotency-Key": crypto.randomUUID() },
    },
    body: pedido,
  });
  if (data === undefined) throw erroDoStatus(response.status, error);
  return data;
}

export function useGravarStatus() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: gravar,
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.raiz }),
  });
}

export function useModelos() {
  return useQuery({
    queryKey: chaves.modelos,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/clicknm/modelos-status"), "ver templates").itens,
  });
}

export function useSalvarModelo() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (corpo: { nome: string; donoTipo: DonoTipo; donoId: string }) =>
      exigir(
        await cliente.POST("/v1/clicknm/modelos-status", {
          params: { header: { "Idempotency-Key": crypto.randomUUID() } },
          body: corpo,
        }),
        "salvar template",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.modelos }),
  });
}
