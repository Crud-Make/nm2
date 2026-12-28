import { ehStatus, ErroDaApi } from "@/api/erro";

import type { Chave, Provedor } from "./api/chaves";

export const PROVEDORES: Record<Provedor, { nome: string; uso: string }> = {
  openai: { nome: "OpenAI", uso: "agentes, voz e base de conhecimento" },
  minutonm: { nome: "OpenAI", uso: "MinutoNM (minutas)" },
  google_client_id: { nome: "Google", uso: "ID do cliente" },
  google_client_secret: { nome: "Google", uso: "chave secreta" },
};

const ESTADOS: Record<Chave["estado"], string> = {
  configurada: "Configurada",
  faltando: "Faltando",
  invalida: "Recusada pelo provedor",
  sem_credito: "Sem crédito no provedor",
};

const ORIGENS: Record<Chave["origem"], string | undefined> = {
  tela: "pela tela",
  env: "pelo arquivo do servidor",
  nenhuma: undefined,
};

export function estadoEmFrase(chave: Chave): string {
  return ESTADOS[chave.estado];
}

export function origemEmFrase(chave: Chave): string | undefined {
  return ORIGENS[chave.origem];
}

const formatoDaData = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "America/Sao_Paulo",
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
});

// "28/10/2026 14:05", sempre no fuso de São Paulo
export function dataDaTroca(iso: string): string {
  return formatoDaData.format(new Date(iso)).replace(",", "");
}

// o title da API diz por que o teste falhou, com etapa, modelo, HTTP e código do provedor entre colchetes
function motivo(erro: unknown, padrao: string): string {
  const titulo = erro instanceof ErroDaApi ? erro.titulo?.trim() : undefined;
  if (!titulo) return padrao;
  return titulo.charAt(0).toUpperCase() + titulo.slice(1);
}

export function erroAoSalvar(erro: unknown): string {
  if (ehStatus(erro, 422))
    return `${motivo(erro, "O provedor recusou a chave")}. A chave anterior segue valendo.`;
  if (ehStatus(erro, 503))
    return `${motivo(erro, "Não deu para testar agora")}. Nada foi gravado; tente de novo.`;
  return "Não foi possível salvar a chave. Tente de novo.";
}
