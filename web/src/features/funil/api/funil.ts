import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, ehStatus, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";
import { MOTIVOS } from "../regras";

type Quadro = paths["/v1/funil"]["get"]["responses"]["200"]["content"]["application/json"];
export type ColunaFunil = Quadro["colunas"][number];
export type CartaoFunil = ColunaFunil["cartoes"][number];

const CHAVE = ["funil", "quadro"] as const;

interface Pedido {
  contatoId: string;
  de: string;
  para: string;
  chave: string;
}

function texto(corpo: object, chave: "detail" | "title"): string | undefined {
  if (!(chave in corpo)) return undefined;
  const valor: unknown = Reflect.get(corpo, chave);
  return typeof valor === "string" && valor !== "" ? valor : undefined;
}

function motivoDe(corpo: unknown): string | undefined {
  if (typeof corpo !== "object" || corpo === null) return undefined;
  return texto(corpo, "detail") ?? texto(corpo, "title");
}

export function textoDoMover(erro: unknown): string {
  if (ehStatus(erro, 409)) return "Este contato já mudou de etapa";
  if (erro instanceof ErroDaApi && erro.titulo !== undefined) {
    return `Não foi possível mover: ${erro.titulo}`;
  }
  return "Não foi possível mover: tente de novo";
}

async function lerQuadro(busca: string | undefined) {
  const params = busca === undefined ? {} : { query: { busca } };
  return exigir(await cliente.GET("/v1/funil", { params }), "ver o funil");
}

export function useQuadro(busca: string) {
  const termo = busca === "" ? undefined : busca;
  return useQuery({
    queryKey: [...CHAVE, termo ?? ""],
    queryFn: () => lerQuadro(termo),
    placeholderData: keepPreviousData,
  });
}

async function mover(pedido: Pedido) {
  const { data, error, response } = await cliente.POST("/v1/contatos/{id}/etapa-funil", {
    params: {
      path: { id: pedido.contatoId },
      header: { "Idempotency-Key": pedido.chave },
    },
    body: { de: pedido.de, para: pedido.para },
  });
  if (data === undefined) throw new ErroDaApi(response.status, motivoDe(error), "mover etapa");
  return data;
}

export function useMoverEtapa() {
  const queryClient = useQueryClient();
  const reler = () => queryClient.invalidateQueries({ queryKey: ["funil"] });
  return useMutation({
    mutationFn: mover,
    onSuccess: reler,
    onError: (erro) => {
      // a etapa que a tela viu já não vale (spec 036, item 11)
      if (ehStatus(erro, 409)) void reler();
    },
  });
}

export type CartaoPerdido = Quadro["perdidos"][number];
export type MotivoPerda = CartaoPerdido["motivo"];

interface PedidoDePerda {
  contatoId: string;
  motivo: MotivoPerda;
  texto?: string;
}

async function marcar({ contatoId, motivo, texto }: PedidoDePerda) {
  const { error, response } = await cliente.POST("/v1/contatos/{id}/perda", {
    params: { path: { id: contatoId } },
    body: texto === undefined ? { motivo } : { motivo, texto },
  });
  if (!response.ok) throw new ErroDaApi(response.status, motivoDe(error), "marcar perdido");
}

async function reabrir({ contatoId, para }: { contatoId: string; para?: string }) {
  const { data, error, response } = await cliente.DELETE("/v1/contatos/{id}/perda", {
    params: { path: { id: contatoId }, query: para === undefined ? {} : { para } },
  });
  if (data === undefined) throw new ErroDaApi(response.status, motivoDe(error), "reabrir");
  return data;
}

// sucesso ou 409 (já perdido, já reaberto): o quadro relê
function useGravarERecarregar<P, R>(fn: (pedido: P) => Promise<R>) {
  const queryClient = useQueryClient();
  const reler = () => queryClient.invalidateQueries({ queryKey: ["funil"] });
  return useMutation({
    mutationFn: fn,
    onSuccess: reler,
    onError: (erro) => {
      if (ehStatus(erro, 409)) void reler();
    },
  });
}

export const useMarcarPerdido = () => useGravarERecarregar(marcar);
export const useReabrir = () => useGravarERecarregar(reabrir);

export function textoDoErro(acao: "marcar" | "reabrir", erro: unknown): string {
  const motivo = erro instanceof ErroDaApi ? erro.titulo : undefined;
  return `Não foi possível ${acao}: ${motivo ?? "tente de novo"}`;
}

// motivos de perda ligados do escritório (listas da plataforma), na ordem que o admin deixou
export function useMotivos() {
  return useQuery({
    queryKey: ["funil", "motivos"],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/listas/{tipo}", { params: { path: { tipo: "motivo_perda" } } }),
        "ler motivos de perda",
      ).filter((o) => o.ativa),
  });
}

// rótulo do motivo pela lista do escritório; o mapa fixo e a chave ficam de reserva (carregando ou opção apagada)
export function useRotuloDoMotivo(): (chave: MotivoPerda) => string {
  const { data = [] } = useMotivos();
  return (chave) => data.find((o) => o.chave === chave)?.rotulo ?? MOTIVOS[chave] ?? chave;
}
