import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { paths } from "@/api/esquema";

import { chaves } from "./chaves";
import type { CategoriaProducao, DocumentoProducao } from "./tipos";

export interface PedidoAoCaco {
  categoria: CategoriaProducao;
  tipoDocumento: string;
  area?: string;
  pedido: string;
  clienteId?: string;
  processoId?: string;
  anexos: { nome: string; texto: string }[];
  // a mesma chave devolve o mesmo documento: clicar duas vezes não redige dois
  chave: string;
}

export class ErroDoCaco extends Error {}

const FALHA = "O Caco não conseguiu redigir agora. Tente de novo.";

// 503 traz o motivo, no mesmo formato da IA Jurídica
const MOTIVO: Record<string, string> = {
  sem_chave: "O Caco ainda não foi conectado. Configure a chave na Central de chaves.",
  chave_invalida: "A chave da IA foi recusada. Confira na Central de chaves.",
  sem_credito: "O provedor da IA está sem crédito.",
  limite: "A IA está limitando as chamadas agora. Tente em alguns instantes.",
  falha: FALHA,
};

function motivoDe(erro: unknown): string {
  return typeof erro === "object" &&
    erro !== null &&
    "motivo" in erro &&
    typeof erro.motivo === "string"
    ? erro.motivo
    : "falha";
}

// spec 090, item 8: cada falha vira uma frase que diz o que fazer
function frase(status: number, erro: unknown): string {
  const titulo =
    typeof erro === "object" && erro !== null && "title" in erro && typeof erro.title === "string"
      ? erro.title
      : undefined;
  if (status === 503) return MOTIVO[motivoDe(erro)] ?? FALHA;
  if (status === 402) return "O limite de gasto com IA deste mês acabou.";
  if (status === 429) return "Muitos pedidos seguidos. Espere um minuto e tente de novo.";
  if (status === 504) return "O Caco passou de 2 minutos e nada foi gravado. Tente de novo.";
  if (status === 413) return "Os anexos passaram do tamanho aceito. Tire um e tente de novo.";
  if (status === 404) return titulo ? `${titulo}.` : "Cliente ou processo não encontrado.";
  if (status === 401) return "Sua sessão expirou. Entre de novo.";
  return titulo ?? "Não foi possível redigir agora. Tente de novo.";
}

export function motivoDoCaco(erro: unknown): string {
  return erro instanceof ErroDoCaco ? erro.message : "Não foi possível falar com o Caco.";
}

export function useRedigirDocumento() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ chave, anexos, ...resto }: PedidoAoCaco): Promise<DocumentoProducao> => {
      const { data, error, response } = await cliente.POST("/v1/documentos-producao/redigir", {
        params: { header: { "Idempotency-Key": chave } },
        body: { ...resto, ...(anexos.length > 0 && { anexos }) },
      });
      if (!response.ok || data === undefined) throw new ErroDoCaco(frase(response.status, error));
      return data;
    },
    onSuccess: (doc) => {
      queryClient.setQueryData(chaves.documento(doc.id), doc);
      return queryClient.invalidateQueries({ queryKey: chaves.documentos });
    },
  });
}

export function useReescreverTrecho(id: string) {
  return useMutation({
    mutationFn: async (corpo: { trecho: string; instrucao: string }) => {
      const { data, error, response } = await cliente.POST(
        "/v1/documentos-producao/{id}/reescrever-trecho",
        { params: { path: { id } }, body: corpo },
      );
      if (!response.ok || data === undefined) throw new ErroDoCaco(frase(response.status, error));
      return data.texto;
    },
  });
}

export type PropostaDeAjuste =
  paths["/v1/documentos-producao/{id}/ajustar"]["post"]["responses"][200]["content"]["application/json"];

// spec 093, item 18: instrução vazia e prazo estourado têm frase própria; o resto é o do Caco
function fraseDoAjuste(status: number, erro: unknown): string {
  if (status === 422) return "Escreva o que o Caco deve ajustar no documento.";
  if (status === 504) return "O Caco demorou demais; tente de novo.";
  if (status === 404) return "Documento não encontrado. Feche e abra de novo.";
  return frase(status, erro);
}

// spec 093, item 16: o Caco devolve o documento inteiro ajustado; nada é gravado
export function useAjustarDocumento(id: string) {
  return useMutation({
    mutationFn: async (instrucao: string): Promise<PropostaDeAjuste> => {
      const { data, error, response } = await cliente.POST("/v1/documentos-producao/{id}/ajustar", {
        params: { path: { id } },
        body: { instrucao },
      });
      if (!response.ok || data === undefined)
        throw new ErroDoCaco(fraseDoAjuste(response.status, error));
      return data;
    },
  });
}
