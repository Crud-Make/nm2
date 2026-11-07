import { queryOptions, useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type FormularioPublico = components["schemas"]["FormularioPublico"];
export type Envio = components["schemas"]["EnvioFormulario"];
export type Recebido = components["schemas"]["RespostaEnvioFormulario"];

// o 422 do envio: title = motivo legível, detail = id da pergunta
export class ErroNaPergunta extends ErroDaApi {
  readonly perguntaId: string;

  constructor(perguntaId: string, motivo: string | undefined) {
    super(422, motivo, "enviar formulário");
    this.perguntaId = perguntaId;
  }
}

export type Falha = "indisponivel" | "muitos" | "falha";

// despublicado, apagado, inexistente e de outro escritório chegam iguais (404)
export function falhaDe(erro: unknown): Falha {
  if (!(erro instanceof ErroDaApi)) return "falha";
  if (erro.status === 404) return "indisponivel";
  if (erro.status === 429) return "muitos";
  return "falha";
}

export function opcoesDoFormulario(token: string) {
  return queryOptions({
    queryKey: ["formulario-publico", token],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/publico/formulario/{token}", { params: { path: { token } } }),
        "ver formulário",
      ),
    // 404 não melhora tentando de novo
    retry: false,
  });
}

function texto(corpo: unknown, chave: "title" | "detail") {
  if (typeof corpo !== "object" || corpo === null || !(chave in corpo)) return undefined;
  const valor: unknown = Reflect.get(corpo, chave);
  return typeof valor === "string" ? valor : undefined;
}

async function enviar(token: string, envio: Envio) {
  const r = await cliente.POST("/v1/publico/formulario/{token}", {
    params: { path: { token } },
    body: envio,
  });
  const perguntaId = texto(r.error, "detail");
  if (r.response.status === 422 && perguntaId !== undefined) {
    throw new ErroNaPergunta(perguntaId, texto(r.error, "title"));
  }
  return exigir(r, "enviar formulário");
}

export function useEnviar(token: string) {
  return useMutation({ mutationFn: (envio: Envio) => enviar(token, envio) });
}
