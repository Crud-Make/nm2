import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";

type Esquemas = components["schemas"];

export type CardPainel = Esquemas["CardPainel"];
export type TipoCard = CardPainel["tipo"];
export type ConsultaCard = Esquemas["ConsultaCard"];
export type DadosCard = Esquemas["DadosCard"];
export type PontoSerie = Esquemas["PontoSerie"];
export type ResumoPainel = Esquemas["ResumoPainel"];
export type FiltrosVisualizacao = Esquemas["FiltrosVisualizacao"];

// os tipos que pedem dado ao servidor; texto e link são locais, o resumo e a discussão têm rotas próprias
export type CardConsultado = Exclude<
  CardPainel,
  { tipo: "texto" | "link" | "resumo_ia" | "discussao" }
>;
export type DadosDeSprint = Esquemas["DadosCardSprint"];
export type DadosDeMetas = Esquemas["DadosCardMetas"];

export const ATUALIZAR_A_CADA = 60_000;

// o painel se atualiza sozinho a cada 60 s, só com a aba visível (sem refetch em segundo plano)
export function useConsultaCard(consulta: ConsultaCard) {
  return useQuery({
    queryKey: chaves.card(consulta),
    queryFn: async () =>
      exigir(await cliente.POST("/v1/clicknm/consulta-card", { body: consulta }), "ver o card"),
    refetchInterval: ATUALIZAR_A_CADA,
    refetchIntervalInBackground: false,
  });
}

// 204 = ainda sem resumo: vira null, não erro
export function useResumo(visId: string) {
  return useQuery({
    queryKey: chaves.resumo(visId),
    queryFn: async () => {
      const r = await cliente.GET("/v1/clicknm/visualizacoes/{id}/resumo", {
        params: { path: { id: visId } },
      });
      if (r.response.status === 204) return null;
      return exigir(r, "ver o resumo");
    },
  });
}

// o 429 traz em Retry-After quantos segundos faltam para poder gerar de novo
export class EsperarParaGerar extends ErroDaApi {
  readonly segundos: number;

  constructor(segundos: number) {
    super(429, undefined, "gerar o resumo");
    this.segundos = segundos;
  }
}

export function useGerarResumo(visId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      const r = await cliente.POST("/v1/clicknm/visualizacoes/{id}/resumo", {
        params: { path: { id: visId } },
      });
      if (r.response.status === 429) {
        throw new EsperarParaGerar(Number(r.response.headers.get("Retry-After") ?? 300));
      }
      return exigir(r, "gerar o resumo");
    },
    onSuccess: (resumo) => queryClient.setQueryData(chaves.resumo(visId), resumo),
  });
}
