import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";

import { ErroComMotivo } from "./drive-acervo";

// spec 091, prova no backend: validação dos trechos e raio-X de uma tarefa do ClickUp, lidos do PostgreSQL
export type ValidacaoFragmentos = components["schemas"]["ValidacaoFragmentos"];
export type RaioXTarefa = components["schemas"]["RaioXTarefa"];
export type ProblemaFragmento = components["schemas"]["ProblemaFragmento"];
type Problema = components["schemas"]["Problema"];

// o mesmo padrão do parâmetro {tarefa} no contrato
export const ID_DO_CLICKUP = /^[0-9a-z]{7,12}$/;

interface Resposta<T> {
  data?: T;
  error?: Problema;
  response: Response;
}

function motivo(status: number, problema: Problema | undefined): string {
  if (status === 403) return "Só administrador pode conferir o acervo.";
  return problema?.detail || problema?.title || "Não foi possível concluir. Tente de novo.";
}

function exigirDoAcervo<T>({ data, error, response }: Resposta<T>): T {
  if (response.ok && data !== undefined) return data;
  throw new ErroComMotivo(response.status, motivo(response.status, error));
}

// só no clique: a validação percorre o acervo e pode levar até 60 s
export function useValidarAcervo() {
  return useMutation({
    mutationFn: async (arquivo: string) =>
      exigirDoAcervo(
        await cliente.GET("/v1/conhecimento/validacao", {
          params: { query: { arquivo: arquivo === "" ? undefined : arquivo } },
        }),
      ),
    retry: false,
  });
}

export function useRaioXDaTarefa() {
  return useMutation({
    mutationFn: async (tarefa: string) =>
      exigirDoAcervo(
        await cliente.GET("/v1/conhecimento/tarefas/{tarefa}", {
          params: { path: { tarefa } },
        }),
      ),
    retry: false,
  });
}
