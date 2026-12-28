import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { paths } from "@/api/esquema";

type Corpo<P extends keyof paths> = paths[P] extends {
  post: { requestBody: { content: { "application/json": infer C } } };
}
  ? C
  : never;

export type EntradaDePrazo = Corpo<"/v1/calculos/prazo">;
export type ResultadoDePrazo =
  paths["/v1/calculos/prazo"]["post"]["responses"]["200"]["content"]["application/json"];

// o erro do cálculo diz o que mostrar: perto do campo ou a mensagem geral
export class ErroDoCalculo extends Error {
  readonly campo: string | undefined;

  constructor(mensagem: string, campo?: string) {
    super(mensagem);
    this.campo = campo;
  }
}

function texto(corpo: object, chave: "detail" | "title" | "campo"): string | undefined {
  const valor: unknown = chave in corpo ? Reflect.get(corpo, chave) : undefined;
  return typeof valor === "string" && valor !== "" ? valor : undefined;
}

export function erroDoCalculo(status: number, corpo: unknown): ErroDoCalculo {
  if (status === 429)
    return new ErroDoCalculo("Muitos cálculos seguidos. Espere um minuto e tente de novo.");
  const obj = typeof corpo === "object" && corpo !== null ? corpo : {};
  if (status === 422 || status === 400) {
    const mensagem = texto(obj, "detail") ?? texto(obj, "title") ?? "Confira os dados do cálculo.";
    return new ErroDoCalculo(mensagem, texto(obj, "campo"));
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
