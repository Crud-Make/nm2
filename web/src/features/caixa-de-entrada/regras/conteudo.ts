import type { Mensagem } from "@/api/tipos";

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

export type Conteudo =
  | { tipo: "texto"; texto: string }
  | { tipo: "rotulo"; rotulo: string; legenda?: string }
  | { tipo: "apagada" };

// tipo desconhecido vira "mensagem não suportada" sem quebrar a tela (spec 003, cenário 11)
export function conteudoDaMensagem({ tipo, texto }: Pick<Mensagem, "tipo" | "texto">): Conteudo {
  if (tipo === "apagada") return { tipo: "apagada" };
  if (tipo === "texto") return { tipo: "texto", texto: texto ?? "" };
  const rotulo = Object.hasOwn(rotulos, tipo) ? rotulos[tipo] : undefined;
  const legenda = texto === undefined || texto === "" ? undefined : texto;
  return { tipo: "rotulo", rotulo: rotulo ?? "Mensagem não suportada", legenda };
}
