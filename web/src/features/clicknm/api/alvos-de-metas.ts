import { useMutation } from "@tanstack/react-query";
import { useState } from "react";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";

import { chaveNova, semCorpo, useReler, type Corpo } from "./comum";
import { exigirMeta } from "./metas";

export type NovoAlvo = components["schemas"]["EntradaAlvoMeta"];
export type EdicaoDoAlvo = Corpo<"/v1/clicknm/metas/alvos/{id}", "patch">;
export type AtualizacaoDoAlvo = components["schemas"]["AtualizarAlvoMeta"];

export function useCriarAlvo(metaId: string) {
  return useMutation({
    mutationFn: async (corpo: NovoAlvo) =>
      exigirMeta(
        await cliente.POST("/v1/clicknm/metas/{id}/alvos", {
          params: { path: { id: metaId }, header: chaveNova() },
          body: corpo,
        }),
        "criar o alvo",
      ),
    onSuccess: useReler(),
  });
}

export function useEditarAlvo(id: string) {
  return useMutation({
    mutationFn: async (mudanca: EdicaoDoAlvo) =>
      exigirMeta(
        await cliente.PATCH("/v1/clicknm/metas/alvos/{id}", {
          params: { path: { id } },
          body: mudanca,
        }),
        "editar o alvo",
      ),
    onSuccess: useReler(),
  });
}

export function useApagarAlvo(id: string) {
  return useMutation({
    mutationFn: async () =>
      semCorpo(
        await cliente.DELETE("/v1/clicknm/metas/alvos/{id}", { params: { path: { id } } }),
        "apagar o alvo",
      ),
    onSuccess: useReler(),
  });
}

// número e moeda gravam atual; sim/não grava feito; a nota vai junto para o histórico.
// a Idempotency-Key nasce com o formulário aberto e vai igual em cada reenvio, para o histórico não gravar duas vezes
export function useAtualizarAlvo(id: string) {
  const [chave] = useState(() => crypto.randomUUID());
  return useMutation({
    mutationFn: async (corpo: AtualizacaoDoAlvo) =>
      exigirMeta(
        await cliente.POST("/v1/clicknm/metas/alvos/{id}/atualizar", {
          params: { path: { id }, header: { "Idempotency-Key": chave } },
          body: corpo,
        }),
        "atualizar o alvo",
      ),
    onSuccess: useReler(),
  });
}
