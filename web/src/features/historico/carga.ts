import { z } from "zod";

import type { Carga } from "./api/fotografias";

export const TAMANHO_MAXIMO = 32 * 1024 * 1024;

export interface CamposDaCarga {
  arquivo: File | undefined;
  tamanho: string;
  md5: string;
  sha256: string;
  drive: string;
}

export const CAMPOS_VAZIOS: CamposDaCarga = {
  arquivo: undefined,
  tamanho: "",
  md5: "",
  sha256: "",
  drive: "",
};

// os três valores vêm da conferência independente: sem eles a carga não sai (spec 094, cenário 1)
const esquema = z.object({
  arquivo: z
    .instanceof(File, { message: "Escolha o arquivo .jsonl." })
    .refine((f) => f.size <= TAMANHO_MAXIMO, "Arquivo acima de 32 MB."),
  tamanho: z
    .string()
    .trim()
    .regex(/^[1-9][0-9]*$/, "Informe o tamanho em bytes, só números."),
  md5: z
    .string()
    .trim()
    .toLowerCase()
    .regex(/^[0-9a-f]{32}$/, "O MD5 tem 32 caracteres de 0 a 9 e a a f."),
  sha256: z
    .string()
    .trim()
    .toLowerCase()
    .regex(/^[0-9a-f]{64}$/, "O SHA256 tem 64 caracteres de 0 a 9 e a a f."),
  drive: z.string().trim().max(200, "ID do Drive com até 200 caracteres."),
});

type Validada = { ok: true; carga: Carga } | { ok: false; erro: string };

export function validarCarga(campos: CamposDaCarga): Validada {
  const lido = esquema.safeParse(campos);
  if (!lido.success)
    return { ok: false, erro: lido.error.issues[0]?.message ?? "Revise os campos." };
  const { arquivo, tamanho, md5, sha256, drive } = lido.data;
  return {
    ok: true,
    carga: {
      arquivo,
      tamanhoEsperado: Number(tamanho),
      md5Esperado: md5,
      sha256Esperado: sha256,
      ...(drive === "" ? {} : { driveArquivoId: drive }),
    },
  };
}
