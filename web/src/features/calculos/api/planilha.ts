import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

import { erroDaPlanilha, type ErroDaPlanilha } from "./erro-da-planilha";

// atalhos para os esquemas da spec 094; nada redeclarado à mão
type Esquemas = components["schemas"];
export type TipoDeCalculo = Esquemas["TipoDeCalculo"];
export type GrupoDoCalculo = TipoDeCalculo["grupos"][number];
export type CampoDoCalculo = Esquemas["CampoDoCalculo"];
export type TipoDoCampo = CampoDoCalculo["tipo"];
export type Calculo = Esquemas["Calculo"];
export type CalculoResumo = Esquemas["CalculoResumo"];
export type ResultadoCalculo = Esquemas["ResultadoCalculo"];
export type TabelaDoCalculo = ResultadoCalculo["tabelas"][number];
export type TipoDeValor = Esquemas["TipoDeValorDoCalculo"];
export type CatalogoDeCalculos =
  paths["/v1/calculos/tipos"]["get"]["responses"]["200"]["content"]["application/json"];
export type PedidoDeCalculo = NonNullable<
  paths["/v1/calculos"]["post"]["requestBody"]
>["content"]["application/json"];
export type TipoCalculavel = PedidoDeCalculo["tipo"];
export type AreaDoCalculo = TipoDeCalculo["area"];

// o contrato só aceita os tipos já entregues; os outros aparecem no catálogo, mas não calculam ainda
const CALCULAVEIS: readonly TipoCalculavel[] = [
  "previdenciario_atrasados",
  "alimentos_atrasados",
  "civel_atualizacao",
  "criminal_execucao",
  "criminal_prescricao",
  "trabalhista_rescisao_e_verbas",
];

export function tipoCalculavel(tipo: string): TipoCalculavel | null {
  return CALCULAVEIS.find((t) => t === tipo) ?? null;
}

const CHAVE = ["calculos", "planilha"] as const;

export function useTiposDeCalculo() {
  return useQuery({
    queryKey: [...CHAVE, "tipos"],
    staleTime: 5 * 60_000,
    queryFn: async () => exigir(await cliente.GET("/v1/calculos/tipos"), "ver tipos de cálculo"),
  });
}

export function useCalculosRecentes() {
  return useQuery({
    queryKey: [...CHAVE, "recentes"],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/calculos", { params: { query: { limite: 10 } } }),
        "listar cálculos",
      ).itens,
  });
}

export function useCalculo(id: string | null) {
  return useQuery({
    queryKey: [...CHAVE, "calculo", id],
    enabled: id !== null,
    // o cálculo gravado é imutável; refazer cria outro
    staleTime: Infinity,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/calculos/{id}", { params: { path: { id: id ?? "" } } }),
        "abrir cálculo",
      ),
  });
}

export function useCalcular() {
  const queryClient = useQueryClient();
  return useMutation<Calculo, ErroDaPlanilha, PedidoDeCalculo>({
    mutationFn: async (body) => {
      const { data, error, response } = await cliente.POST("/v1/calculos", { body });
      if (data === undefined) throw erroDaPlanilha(response.status, error);
      return data;
    },
    onSuccess: (calculo) => {
      queryClient.setQueryData([...CHAVE, "calculo", calculo.id], calculo);
      void queryClient.invalidateQueries({ queryKey: [...CHAVE, "recentes"] });
    },
  });
}

// seletor simples do processo: a busca do contrato pela parte do número ou da parte contrária
export function useBuscaDeProcessos(busca: string) {
  const termo = busca.trim();
  return useQuery({
    queryKey: [...CHAVE, "processos", termo],
    enabled: termo.length >= 3,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/processos", { params: { query: { busca: termo } } }),
        "buscar processos",
      ).itens.slice(0, 8),
  });
}
