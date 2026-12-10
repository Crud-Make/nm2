import type { Mensagem } from "@/api/tipos";

import type { Midia } from "./midia";

const rotulos: Record<string, string> = {
  imagem: "Imagem",
  audio: "Áudio",
  video: "Vídeo",
  documento: "Documento",
  figurinha: "Figurinha",
  localizacao: "Localização",
  story_resposta: "Resposta a um story",
  story_mencao: "Mencionou o escritório num story",
  nao_suportada: "Mensagem não suportada",
};

export type TipoDeMidia = "imagem" | "video" | "audio" | "documento";
const tiposDeMidia: readonly string[] = [
  "imagem",
  "video",
  "audio",
  "documento",
];

function ehTipoDeMidia(tipo: string): tipo is TipoDeMidia {
  return tiposDeMidia.includes(tipo);
}

export type Conteudo =
  | { tipo: "texto"; texto: string }
  | { tipo: "midia"; tipoDeMidia: TipoDeMidia; midia: Midia; legenda?: string }
  | { tipo: "rotulo"; rotulo: string; legenda?: string }
  | { tipo: "apagada" };

function semVazio(texto: string | undefined): string | undefined {
  return texto === undefined || texto === "" ? undefined : texto;
}

// tipo desconhecido vira "mensagem não suportada" sem quebrar a tela (spec 003, cenário 11);
// imagem, vídeo, áudio e documento com o arquivo descrito viram mídia de verdade (spec 005, cenários 16 e 17)
export function conteudoDaMensagem({
  tipo,
  texto,
  midia,
}: Pick<Mensagem, "tipo" | "texto" | "midia">): Conteudo {
  if (tipo === "apagada") return { tipo: "apagada" };
  if (tipo === "texto") return { tipo: "texto", texto: texto ?? "" };
  const legenda = semVazio(midia?.legenda) ?? semVazio(texto);
  if (midia !== undefined && ehTipoDeMidia(tipo)) {
    return { tipo: "midia", tipoDeMidia: tipo, midia, legenda };
  }
  const rotulo = Object.hasOwn(rotulos, tipo) ? rotulos[tipo] : undefined;
  return {
    tipo: "rotulo",
    rotulo: rotulo ?? "Mensagem não suportada",
    legenda,
  };
}
