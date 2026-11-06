import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import { useRecarregarTarefa } from "./atividade";

export type AnexoTarefa = components["schemas"]["AnexoTarefa"];

// x-limites do contrato: 25 MB, como o chat (spec 055, item 16)
export const ANEXO_MAX = 25 * 1024 * 1024;

// mesma origem: o cookie da sessão vai junto, sem link público (decisão 008)
export const urlDoAnexo = (id: string) => `/v1/clicknm/anexos/${id}`;

export function tamanhoLegivel(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${Math.round(bytes / 1024)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1).replace(".", ",")} MB`;
}

export class ArquivoGrande extends Error {
  constructor() {
    super("Arquivo maior que 25 MB. Envie um arquivo menor.");
  }
}

async function enviar(tarefaId: string, arquivo: File) {
  if (arquivo.size > ANEXO_MAX) throw new ArquivoGrande();
  const r = await cliente.POST("/v1/tarefas/{id}/anexos", {
    params: { path: { id: tarefaId }, header: { "Idempotency-Key": crypto.randomUUID() } },
    body: { arquivo },
    bodySerializer: (corpo) => {
      const dados = new FormData();
      // o nome vai explícito: é o que aparece na lista de anexos
      dados.append("arquivo", corpo.arquivo, arquivo.name);
      return dados;
    },
  });
  return exigir(r, "enviar o arquivo");
}

export function useEnviarAnexo(tarefaId: string) {
  const recarregar = useRecarregarTarefa(tarefaId);
  return useMutation({
    mutationFn: (arquivo: File) => enviar(tarefaId, arquivo),
    onSuccess: recarregar,
  });
}

export function useApagarAnexo(tarefaId: string) {
  const recarregar = useRecarregarTarefa(tarefaId);
  return useMutation({
    mutationFn: async (id: string) => {
      const opcoes = { params: { path: { id } } };
      const { response } = await cliente.DELETE("/v1/clicknm/anexos/{id}", opcoes);
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "apagar o arquivo");
    },
    onSuccess: recarregar,
  });
}

// o texto do erro fica perto do botão; 403 e 413 dizem o porquê
export function textoDoErroDeAnexo(erro: unknown, reserva: string): string {
  if (erro instanceof ArquivoGrande) return erro.message;
  if (erro instanceof ErroDaApi) {
    if (erro.status === 403) return "Só quem enviou o arquivo, o gestor ou o admin pode apagá-lo.";
    if (erro.status === 413) return "Arquivo maior que 25 MB. Envie um arquivo menor.";
    if (erro.titulo !== undefined && erro.titulo !== "") return erro.titulo;
  }
  return reserva;
}
