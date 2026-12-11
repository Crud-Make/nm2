import { ehStatus, ErroDaApi } from "@/api/erro";

import type { DocumentoDoProcesso } from "./api/arquivos";
import type { Aderencia, Minuta, Modo } from "./api/minutas";
import { perfilSumiu } from "./api/perfis";

export const ESTADOS_DA_MINUTA: Record<Minuta["estado"], string> = {
  gerando: "Gerando",
  aguardando_roteiro: "Aguardando roteiro",
  pronta: "Pronta para revisão",
  falhou: "Não gerada",
  descartada: "Descartada",
};

export const ESTADOS_DO_DOCUMENTO: Record<
  DocumentoDoProcesso["estado"],
  string
> = {
  extraindo: "Lendo o texto",
  pronto: "Pronto",
  ilegivel: "Ilegível",
  grande_demais: "Grande demais",
};

export const ORIGENS_DO_DOCUMENTO: Record<
  NonNullable<DocumentoDoProcesso["origem"]>,
  string
> = {
  pdf: "PDF",
  texto: "Texto",
  link: "Link",
  audio: "Áudio",
  video: "Vídeo",
  print: "Print",
  natjus: "NatJus",
  pncp: "PNCP",
};

// áudio e vídeo em extração estão sendo transcritos, não lidos
export function estadoDoDocumento(
  d: Pick<DocumentoDoProcesso, "estado" | "origem">,
): string {
  const midia = d.origem === "audio" || d.origem === "video";
  return midia && d.estado === "extraindo"
    ? "Transcrevendo…"
    : ESTADOS_DO_DOCUMENTO[d.estado];
}

// "1 h 12 min", "2 h", "8 min"; abaixo de um minuto, "menos de 1 min"
export function formatarDuracao(segundos: number): string {
  const minutos = Math.floor(segundos / 60);
  if (minutos === 0) return "menos de 1 min";
  const horas = Math.floor(minutos / 60);
  const resto = minutos % 60;
  if (horas === 0) return `${resto} min`;
  return resto === 0 ? `${horas} h` : `${horas} h ${resto} min`;
}

const dataHora = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "America/Sao_Paulo",
});

export function formatarDataHora(iso: string): string {
  return dataHora.format(new Date(iso)).replace(",", "");
}

const real = new Intl.NumberFormat("pt-BR", {
  style: "currency",
  currency: "BRL",
});

// custo vem em centavos com casas decimais (numeric 12,4)
export function formatarCusto(centavos: number | null | undefined): string {
  if (centavos === null || centavos === undefined) return "—";
  return real.format(centavos / 100);
}

const MB = 1024 * 1024;
export function formatarTamanho(bytes: number): string {
  return bytes >= MB
    ? `${(bytes / MB).toLocaleString("pt-BR", { maximumFractionDigits: 1 })} MB`
    : `${Math.max(1, Math.round(bytes / 1024))} KB`;
}

const tituloDe = (erro: unknown) =>
  erro instanceof ErroDaApi ? erro.titulo : undefined;

// 422 da aderência (spec 056, item 14): Molde com modelo PDF, ou aderência que não vale para o pedido
function mensagemDaAderencia(erro: unknown): string | undefined {
  const titulo = tituloDe(erro);
  if (titulo === "o Molde precisa do modelo em .docx")
    return "O Molde precisa do modelo em .docx. Escolha outro modelo ou a aderência Rigoroso.";
  if (titulo?.includes("aderencia") === true)
    return "A aderência não vale para este pedido: o Molde precisa de modelo .docx e geração Instantânea.";
  return undefined;
}

const ARTIGO_FORA = "artigo fora do acervo: ";

// 422 da legislação e da pesquisa web (spec 056-C3): o título diz o primeiro artigo que faltou
function mensagemDaLegislacao(erro: unknown): string | undefined {
  const titulo = tituloDe(erro);
  if (titulo?.startsWith(ARTIGO_FORA) === true)
    return `${titulo.slice(ARTIGO_FORA.length)} não está no acervo de legislação. Tire-o do contexto e peça de novo.`;
  if (titulo === "pesquisa web não se aplica ao chat nem ao Molde")
    return "A pesquisa na web vale só na minuta e na análise, fora do Molde.";
  if (titulo === "artigos de legislação não se aplicam ao Molde")
    return "O Molde não usa legislação. Tire os artigos do contexto ou escolha outra aderência.";
  return undefined;
}

// erro do POST /v1/minutas: o 409 diz que algum documento não está pronto; o 422, aderência ou origem inválida
export function mensagemDoPedido(erro: unknown): string {
  const aderencia = ehStatus(erro, 422)
    ? (mensagemDaLegislacao(erro) ?? mensagemDaAderencia(erro))
    : undefined;
  if (aderencia !== undefined) return aderencia;
  if (ehStatus(erro, 409))
    return "Algum documento marcado ainda está sendo lido ou não pôde ser lido. Desmarque ou espere.";
  if (perfilSumiu(erro))
    return "O perfil escolhido não existe mais. Escolha outro ou peça sem perfil.";
  if (ehStatus(erro, 404))
    return "A conversa ou análise de origem não está mais disponível.";
  if (ehStatus(erro, 422))
    return "A conversa ou análise de origem precisa ser deste cliente e não pode estar descartada.";
  if (ehStatus(erro, 429))
    return "Muitos pedidos seguidos. Espere um minuto e peça de novo.";
  return "Não foi possível fazer o pedido. Tente de novo em instantes.";
}

const ETAPAS_DA_GERACAO: Record<NonNullable<Minuta["etapa"]>, string> = {
  fatos: "Extraindo os fatos do caso",
  estrutura: "Montando a estrutura pelo modelo",
  redacao: "Redigindo a peça",
};

// a análise faz fatos → parecer, sem estrutura; o parecer vem na etapa de redação
export function textoDaEtapa(
  minuta: Pick<Minuta, "modo" | "etapa">,
): string | undefined {
  if (minuta.etapa === undefined) return undefined;
  if (modoDe(minuta) === "analise" && minuta.etapa === "redacao")
    return "Escrevendo o parecer";
  return ETAPAS_DA_GERACAO[minuta.etapa];
}

export const NOMES_DO_MODO: Record<Modo, string> = {
  minuta: "Minuta",
  chat: "Chat",
  analise: "Análise",
};

// a minuta antiga (antes da 056-A2) não traz o modo: é minuta
export const modoDe = (minuta: { modo?: Modo }): Modo =>
  minuta.modo ?? "minuta";

// o estilo que a geração seguiu; perfil apagado depois perde o nome
export function textoDoEstilo(
  minuta: Pick<Minuta, "estilo" | "perfilNome">,
): string | undefined {
  if (minuta.estilo === "proprio") return "Estilo: seu";
  if (minuta.estilo === "neutro") return "Estilo neutro (envie 3 peças suas)";
  if (minuta.estilo === "perfil") {
    return minuta.perfilNome === undefined
      ? "Perfil apagado"
      : `Perfil: ${minuta.perfilNome}`;
  }
  return undefined;
}

export const NOMES_DA_ADERENCIA: Record<Aderencia, string> = {
  flexivel: "Flexível",
  rigoroso: "Rigoroso",
  molde: "Molde",
};

// a aderência só diz algo na minuta feita com modelo
export function textoDaAderencia(
  minuta: Pick<Minuta, "modo" | "modeloId" | "aderencia">,
): string | undefined {
  if (modoDe(minuta) !== "minuta" || minuta.modeloId === undefined)
    return undefined;
  if (minuta.aderencia === undefined) return undefined;
  return `Aderência: ${NOMES_DA_ADERENCIA[minuta.aderencia]}`;
}

// os artigos de legislação que entraram no contexto da geração
export function textoDosArtigos(
  minuta: Pick<Minuta, "artigos">,
): string | undefined {
  const artigos = minuta.artigos ?? [];
  if (artigos.length === 0) return undefined;
  return `Legislação: ${artigos.map((a) => `${a.norma} ${a.numero}`).join(", ")}`;
}

export const PESQUISA_WEB_INDISPONIVEL =
  "Pesquisa web indisponível: saiu sem consultar a internet";
