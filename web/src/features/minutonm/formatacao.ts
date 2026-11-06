import { ehStatus } from "@/api/erro";

import type { DocumentoDoProcesso } from "./api/arquivos";
import type { Minuta, Modo } from "./api/minutas";
import { perfilSumiu } from "./api/perfis";

export const ESTADOS_DA_MINUTA: Record<Minuta["estado"], string> = {
  gerando: "Gerando",
  aguardando_roteiro: "Aguardando roteiro",
  pronta: "Pronta para revisão",
  falhou: "Não gerada",
  descartada: "Descartada",
};

export const ESTADOS_DO_DOCUMENTO: Record<DocumentoDoProcesso["estado"], string> = {
  extraindo: "Lendo o texto",
  pronto: "Pronto",
  ilegivel: "Ilegível",
  grande_demais: "Grande demais",
};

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

const real = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" });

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

// erro do POST /v1/minutas: o 409 diz que algum documento não está pronto; o 422, origem inválida
export function mensagemDoPedido(erro: unknown): string {
  if (ehStatus(erro, 409))
    return "Algum documento marcado ainda está sendo lido ou não pôde ser lido. Desmarque ou espere.";
  if (perfilSumiu(erro))
    return "O perfil escolhido não existe mais. Escolha outro ou peça sem perfil.";
  if (ehStatus(erro, 404)) return "A conversa ou análise de origem não está mais disponível.";
  if (ehStatus(erro, 422))
    return "A conversa ou análise de origem precisa ser deste cliente e não pode estar descartada.";
  if (ehStatus(erro, 429)) return "Muitos pedidos seguidos. Espere um minuto e peça de novo.";
  return "Não foi possível fazer o pedido. Tente de novo em instantes.";
}

const ETAPAS_DA_GERACAO: Record<NonNullable<Minuta["etapa"]>, string> = {
  fatos: "Extraindo os fatos do caso",
  estrutura: "Montando a estrutura pelo modelo",
  redacao: "Redigindo a peça",
};

// a análise faz fatos → parecer, sem estrutura; o parecer vem na etapa de redação
export function textoDaEtapa(minuta: Pick<Minuta, "modo" | "etapa">): string | undefined {
  if (minuta.etapa === undefined) return undefined;
  if (modoDe(minuta) === "analise" && minuta.etapa === "redacao") return "Escrevendo o parecer";
  return ETAPAS_DA_GERACAO[minuta.etapa];
}

export const NOMES_DO_MODO: Record<Modo, string> = {
  minuta: "Minuta",
  chat: "Chat",
  analise: "Análise",
};

// a minuta antiga (antes da 056-A2) não traz o modo: é minuta
export const modoDe = (minuta: { modo?: Modo }): Modo => minuta.modo ?? "minuta";

// o estilo que a geração seguiu; perfil apagado depois perde o nome
export function textoDoEstilo(minuta: Pick<Minuta, "estilo" | "perfilNome">): string | undefined {
  if (minuta.estilo === "proprio") return "Estilo: seu";
  if (minuta.estilo === "neutro") return "Estilo neutro (envie 3 peças suas)";
  if (minuta.estilo === "perfil") {
    return minuta.perfilNome === undefined ? "Perfil apagado" : `Perfil: ${minuta.perfilNome}`;
  }
  return undefined;
}
