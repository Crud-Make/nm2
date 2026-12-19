import { useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { chaves } from "./chat";
import { chaveMensagens } from "./mensagens";

export type AnexoChat = components["schemas"]["AnexoChat"];

// limites do contrato (x-limites): anexo 25 MB, capa 3 MB, áudio 10 min (spec 041, itens 9 e 12)
export const ANEXO_MAX = 25 * 1024 * 1024;
export const CAPA_MAX = 3 * 1024 * 1024;
export const AUDIO_MAX_S = 600;

// mesma origem: o cookie da sessão vai junto, sem link público (decisão 008)
export const urlDoAnexo = (id: string) => `/v1/chat/anexos/${id}`;
export const urlDaCapa = (id: string, versao: string) =>
  `/v1/chat/conversas/${id}/capa?v=${encodeURIComponent(versao)}`;

export interface EnvioDeAnexo {
  arquivo: Blob;
  idCliente: string;
  texto?: string;
  respostaAId?: string;
  duracaoSegundos?: number;
  // contexto do Caco na controladoria (spec 077, 4b)
  pastaClienteId?: string;
}

function formulario(e: EnvioDeAnexo): FormData {
  const dados = new FormData();
  // o nome vai explícito: é o que aparece na bolha e no painel
  dados.append(
    "arquivo",
    e.arquivo,
    e.arquivo instanceof File ? e.arquivo.name : "arquivo",
  );
  dados.append("idCliente", e.idCliente);
  if (e.texto !== undefined && e.texto !== "") dados.append("texto", e.texto);
  if (e.respostaAId !== undefined) dados.append("respostaAId", e.respostaAId);
  if (e.duracaoSegundos !== undefined)
    dados.append("duracaoSegundos", String(e.duracaoSegundos));
  if (e.pastaClienteId !== undefined)
    dados.append("pastaClienteId", e.pastaClienteId);
  return dados;
}

export function useEnviarAnexo(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (envio: EnvioDeAnexo) =>
      exigir(
        await cliente.POST("/v1/chat/conversas/{id}/mensagens/anexo", {
          params: { path: { id } },
          body: envio,
          bodySerializer: formulario,
        }),
        "enviar anexo",
      ),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: chaveMensagens(id) });
      void qc.invalidateQueries({ queryKey: chaves.listas });
    },
  });
}

export async function enviarCapa(id: string, arquivo: File) {
  return exigir(
    await cliente.PUT("/v1/chat/conversas/{id}/capa", {
      params: { path: { id } },
      body: { arquivo },
      bodySerializer: (corpo) => {
        const dados = new FormData();
        dados.append("arquivo", corpo.arquivo);
        return dados;
      },
    }),
    "trocar capa",
  );
}

export function useTrocarCapa(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (arquivo: File) => enviarCapa(id, arquivo),
    onSuccess: () => void qc.invalidateQueries({ queryKey: chaves.listas }),
  });
}

export function tamanhoLegivel(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1).replace(".", ",")} MB`;
}
