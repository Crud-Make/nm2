import { useMutation } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { semCorpo, useReler } from "./comum";

// "espera por" e "bloqueia" são a mesma dependência vista de cada lado; relação não bloqueia
export type TipoDeLigacao = "esperaPor" | "bloqueia" | "relacionada";

interface Ligacao {
  tipo: TipoDeLigacao;
  outraId: string;
}

async function ligar(tarefaId: string, { tipo, outraId }: Ligacao) {
  const path = { id: tarefaId };
  if (tipo === "relacionada") {
    const r = await cliente.POST("/v1/tarefas/{id}/relacoes", {
      params: { path },
      body: { tarefaId: outraId },
    });
    return exigir(r, "relacionar tarefa");
  }
  const body = tipo === "esperaPor" ? { esperaPorId: outraId } : { bloqueiaId: outraId };
  return exigir(
    await cliente.POST("/v1/tarefas/{id}/dependencias", { params: { path }, body }),
    "ligar dependência",
  );
}

async function desligar(tarefaId: string, { tipo, outraId }: Ligacao) {
  const path = { id: tarefaId, outraId };
  if (tipo === "relacionada") {
    const r = await cliente.DELETE("/v1/tarefas/{id}/relacoes/{outraId}", { params: { path } });
    return semCorpo(r, "desfazer relação");
  }
  const r = await cliente.DELETE("/v1/tarefas/{id}/dependencias/{outraId}", { params: { path } });
  semCorpo(r, "desligar dependência");
}

export function useLigacoes(tarefaId: string) {
  const reler = useReler();
  return {
    ligar: useMutation({ mutationFn: (l: Ligacao) => ligar(tarefaId, l), onSuccess: reler }),
    desligar: useMutation({ mutationFn: (l: Ligacao) => desligar(tarefaId, l), onSettled: reler }),
  };
}
