import { z } from "zod";

import type { EdicaoDaResposta, NovaResposta, RespostaRapida } from "./api/respostas";

export interface Campos {
  titulo: string;
  atalho: string;
  texto: string;
}

// limites da spec 059, regra 10: sem espaço nas pontas
const esquema = z.object({
  titulo: z.string().trim().min(1, "Dê um título.").max(80, "Título com até 80 caracteres."),
  texto: z.string().trim().min(1, "Escreva o texto.").max(4096, "Texto com até 4.096 caracteres."),
  atalho: z.string().trim().max(40, "Atalho com até 40 caracteres."),
});

type Validado = { ok: true; campos: Campos } | { ok: false; erro: string };

export function validar(campos: Campos): Validado {
  const lido = esquema.safeParse(campos);
  if (lido.success) return { ok: true, campos: lido.data };
  return { ok: false, erro: lido.error.issues[0]?.message ?? "Revise os campos." };
}

export function camposDe(resposta?: RespostaRapida): Campos {
  return {
    titulo: resposta?.titulo ?? "",
    atalho: resposta?.atalho ?? "",
    texto: resposta?.texto ?? "",
  };
}

export function novaResposta(campos: Campos, compartilhada: boolean): NovaResposta {
  const { titulo, texto, atalho } = campos;
  return atalho === ""
    ? { titulo, texto, compartilhada }
    : { titulo, texto, atalho, compartilhada };
}

// só o que mudou; vazio = nada a salvar (a API devolve 400, regra 12)
export function mudancas(original: RespostaRapida, campos: Campos): EdicaoDaResposta {
  const edicao: EdicaoDaResposta = {};
  if (campos.titulo !== original.titulo) edicao.titulo = campos.titulo;
  if (campos.texto !== original.texto) edicao.texto = campos.texto;
  if (campos.atalho !== "" && campos.atalho !== original.atalho) edicao.atalho = campos.atalho;
  return edicao;
}
