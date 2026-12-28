import { z } from "zod";

import type { DecisaoDaRevisao } from "./api/revisao";

export const MAXIMO_DA_REVISAO = 200;

const esquema = z.object({
  decisao: z.enum(["liberar", "manter_restrito"], {
    message: "Escolha Liberar ou Manter restrito.",
  }),
  motivo: z
    .string()
    .trim()
    .min(5, "Escreva o motivo com ao menos 5 caracteres.")
    .max(500, "Motivo com até 500 caracteres."),
});

type Validada =
  | { ok: true; decisao: DecisaoDaRevisao; motivo: string }
  | { ok: false; erro: string };

// a decisão de segurança sempre leva motivo (spec 094, Fase 2, item 4)
export function validarRevisao(decisao: string, motivo: string): Validada {
  const lido = esquema.safeParse({ decisao, motivo });
  if (!lido.success)
    return { ok: false, erro: lido.error.issues[0]?.message ?? "Revise a decisão e o motivo." };
  return { ok: true, ...lido.data };
}
