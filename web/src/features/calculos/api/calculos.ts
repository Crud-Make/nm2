import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Corpo<P extends keyof paths> = paths[P] extends {
  post: { requestBody: { content: { "application/json": infer C } } };
}
  ? C
  : never;

export type EntradaDePrazo = Corpo<"/v1/calculos/prazo">;
export type EntradaDeAtrasados = Corpo<"/v1/calculos/atrasados-previdenciarios">;
export type ResultadoDePrazo =
  paths["/v1/calculos/prazo"]["post"]["responses"]["200"]["content"]["application/json"];
export type ResultadoDeAtrasados =
  paths["/v1/calculos/atrasados-previdenciarios"]["post"]["responses"]["200"]["content"]["application/json"];
type Erro422 =
  paths["/v1/calculos/atrasados-previdenciarios"]["post"]["responses"]["422"]["content"]["application/problem+json"];
export type IndiceFaltando = NonNullable<Erro422["faltando"]>[number];
export type SerieDeIndice =
  paths["/v1/calculos/indices"]["get"]["responses"]["200"]["content"]["application/json"]["series"][number];

// o erro do cálculo diz o que mostrar: perto do campo, a lista do que falta ou a mensagem geral
export class ErroDoCalculo extends Error {
  readonly campo: string | undefined;
  readonly faltando: IndiceFaltando[];

  constructor(mensagem: string, campo?: string, faltando: IndiceFaltando[] = []) {
    super(mensagem);
    this.campo = campo;
    this.faltando = faltando;
  }
}

const SEM_INDICES = "Os índices ainda não foram importados. Tente de novo em alguns minutos.";

function texto(corpo: object, chave: "detail" | "title" | "campo"): string | undefined {
  const valor: unknown = chave in corpo ? Reflect.get(corpo, chave) : undefined;
  return typeof valor === "string" && valor !== "" ? valor : undefined;
}

function faltandoDe(corpo: object): IndiceFaltando[] {
  const valor: unknown = "faltando" in corpo ? corpo.faltando : undefined;
  return Array.isArray(valor) ? valor.filter(ehFaltando) : [];
}

function ehFaltando(item: unknown): item is IndiceFaltando {
  return typeof item === "object" && item !== null && "indice" in item && "meses" in item;
}

export function erroDoCalculo(status: number, corpo: unknown): ErroDoCalculo {
  if (status === 503) return new ErroDoCalculo(SEM_INDICES);
  if (status === 429)
    return new ErroDoCalculo("Muitos cálculos seguidos. Espere um minuto e tente de novo.");
  const obj = typeof corpo === "object" && corpo !== null ? corpo : {};
  if (status === 422 || status === 400) {
    const mensagem = texto(obj, "detail") ?? texto(obj, "title") ?? "Confira os dados do cálculo.";
    return new ErroDoCalculo(mensagem, texto(obj, "campo"), faltandoDe(obj));
  }
  return new ErroDoCalculo("Não foi possível calcular agora. Tente de novo em instantes.");
}

export function useCalcularPrazo() {
  return useMutation<ResultadoDePrazo, ErroDoCalculo, EntradaDePrazo>({
    mutationFn: async (body) => {
      const { data, error, response } = await cliente.POST("/v1/calculos/prazo", { body });
      if (data === undefined) throw erroDoCalculo(response.status, error);
      return data;
    },
  });
}

export function useCalcularAtrasados() {
  return useMutation<ResultadoDeAtrasados, ErroDoCalculo, EntradaDeAtrasados>({
    mutationFn: async (body) => {
      const { data, error, response } = await cliente.POST(
        "/v1/calculos/atrasados-previdenciarios",
        { body },
      );
      if (data === undefined) throw erroDoCalculo(response.status, error);
      return data;
    },
  });
}

export function useIndices() {
  return useQuery({
    queryKey: ["calculos", "indices"],
    queryFn: async () => exigir(await cliente.GET("/v1/calculos/indices"), "ver índices").series,
  });
}

// o nome do escritório vai no cabeçalho da memória de cálculo (spec 035, item 13)
export function useEscritorio() {
  return useQuery({
    queryKey: ["calculos", "escritorio"],
    staleTime: Infinity,
    queryFn: async () => exigir(await cliente.GET("/v1/eu"), "ler sessão"),
    select: (eu) => eu.escritorio.nome,
  });
}
