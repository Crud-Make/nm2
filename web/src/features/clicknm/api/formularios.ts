import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chaves";
import { chaveNova, type Corpo } from "./comum";

type Esquemas = components["schemas"];
export type Formulario = Esquemas["Formulario"];
export type Pergunta = Esquemas["PerguntaFormulario"];
export type TipoPergunta = Esquemas["TipoPerguntaFormulario"];
export type ConfigFormulario = Esquemas["ConfigFormulario"];
export type NovoFormulario = Esquemas["EntradaFormulario"];
export type EdicaoDoFormulario = Corpo<"/v1/clicknm/formularios/{id}", "patch">;

// o 422 do gestor: title = motivo, detail = caminho (perguntas[2].destino, config.statusId)
export class ErroDoFormulario extends ErroDaApi {
  readonly caminho: string | undefined;

  constructor(status: number, corpo: unknown, operacao: string) {
    super(status, texto(corpo, "title"), operacao);
    this.caminho = texto(corpo, "detail");
  }
}

function texto(corpo: unknown, chave: "title" | "detail") {
  if (typeof corpo !== "object" || corpo === null || !(chave in corpo)) return undefined;
  const valor: unknown = Reflect.get(corpo, chave);
  return typeof valor === "string" ? valor : undefined;
}

function exigirComCaminho<T>(
  r: { data?: T; error?: unknown; response: Response },
  operacao: string,
): T {
  if (r.response.status === 422) throw new ErroDoFormulario(422, r.error, operacao);
  return exigir(r, operacao);
}

export function useFormularios(listaId: string) {
  return useQuery({
    queryKey: chaves.formularios(listaId),
    queryFn: async () => {
      const r = await cliente.GET("/v1/clicknm/listas/{id}/formularios", {
        params: { path: { id: listaId } },
      });
      return exigir(r, "ver os formulários").itens;
    },
  });
}

const acao = {
  publicar: "/v1/clicknm/formularios/{id}/publicar",
  despublicar: "/v1/clicknm/formularios/{id}/despublicar",
  "novo-token": "/v1/clicknm/formularios/{id}/novo-token",
} as const;
export type AcaoDoFormulario = keyof typeof acao;

const escrever = {
  criar: async ({ listaId, ...corpo }: NovoFormulario & { listaId: string }) =>
    exigirComCaminho(
      await cliente.POST("/v1/clicknm/listas/{id}/formularios", {
        params: { path: { id: listaId }, header: chaveNova() },
        body: corpo,
      }),
      "criar formulário",
    ),
  editar: async ({ id, ...corpo }: EdicaoDoFormulario & { id: string }) =>
    exigirComCaminho(
      await cliente.PATCH("/v1/clicknm/formularios/{id}", {
        params: { path: { id } },
        body: corpo,
      }),
      "editar formulário",
    ),
  agir: async ({ id, tipo }: { id: string; tipo: AcaoDoFormulario }) =>
    exigir(await cliente.POST(acao[tipo], { params: { path: { id } } }), tipo),
  // a imagem da capa grava na hora, fora do rascunho (spec 055-F2)
  subirCapa: async ({ id, arquivo }: { id: string; arquivo: File }) =>
    exigir(
      await cliente.POST("/v1/clicknm/formularios/{id}/capa", {
        params: { path: { id } },
        body: { arquivo },
        bodySerializer: (corpo) => {
          const dados = new FormData();
          dados.append("arquivo", corpo.arquivo, arquivo.name);
          return dados;
        },
      }),
      "subir capa",
    ),
  apagarCapa: async (id: string) =>
    exigir(
      await cliente.DELETE("/v1/clicknm/formularios/{id}/capa", { params: { path: { id } } }),
      "apagar capa",
    ),
};

// toda escrita relê a lista dos formulários dessa lista
export function useEscritasDoFormulario(listaId: string) {
  const queryClient = useQueryClient();
  const reler = () => queryClient.invalidateQueries({ queryKey: chaves.formularios(listaId) });
  return {
    criar: useMutation({ mutationFn: escrever.criar, onSuccess: reler }),
    editar: useMutation({ mutationFn: escrever.editar, onSuccess: reler }),
    agir: useMutation({ mutationFn: escrever.agir, onSuccess: reler }),
    subirCapa: useMutation({ mutationFn: escrever.subirCapa, onSuccess: reler }),
    apagarCapa: useMutation({ mutationFn: escrever.apagarCapa, onSuccess: reler }),
  };
}
export type EscritasDoFormulario = ReturnType<typeof useEscritasDoFormulario>;
