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

export type Falha = "indisponivel" | "muitos" | "grande" | "falha";

// a imagem da capa é pública pelo token, como a página
export const urlDaCapa = (token: string) =>
  `/v1/publico/formulario/${encodeURIComponent(token)}/capa`;

// despublicado, apagado, inexistente e de outro escritório chegam iguais (404)
export function falhaDe(erro: unknown): Falha {
  if (!(erro instanceof ErroDaApi)) return "falha";
  if (erro.status === 404) return "indisponivel";
  if (erro.status === 429) return "muitos";
  if (erro.status === 413) return "grande";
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

export interface EnvioComArquivos {
  envio: Envio;
  // na ordem do arquivoIndice das respostas
  arquivos: readonly File[];
}

// com arquivo ou assinatura vai em multipart (respostas em JSON + arquivos); sem, o JSON puro da F1
function postar(token: string, { envio, arquivos }: EnvioComArquivos) {
  const params = { path: { token } };
  if (arquivos.length === 0)
    return cliente.POST("/v1/publico/formulario/{token}", { params, body: envio });
  const respostas = JSON.stringify(envio);
  return cliente.POST("/v1/publico/formulario/{token}", {
    params,
    body: { respostas },
    bodySerializer: () => {
      const dados = new FormData();
      dados.append("respostas", respostas);
      for (const arquivo of arquivos) dados.append("arquivos", arquivo, arquivo.name);
      return dados;
    },
  });
}

async function enviar(token: string, pedido: EnvioComArquivos) {
  const r = await postar(token, pedido);
  const perguntaId = texto(r.error, "detail");
  if (r.response.status === 422 && perguntaId !== undefined) {
    throw new ErroNaPergunta(perguntaId, texto(r.error, "title"));
  }
  return exigir(r, "enviar formulário");
}

export function useEnviar(token: string) {
  return useMutation({ mutationFn: (pedido: EnvioComArquivos) => enviar(token, pedido) });
}
