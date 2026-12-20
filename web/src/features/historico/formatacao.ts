import type { Area, Categoria, Dimensao, Fotografia, NomeDaDimensao } from "./api/tipos";

const formato = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "America/Sao_Paulo",
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

// dd/mm/aaaa hh:mm em São Paulo
export function dataEHora(iso: string): string {
  return formato.format(new Date(iso)).replace(",", "");
}

export const numero = (n: number) => n.toLocaleString("pt-BR");

export const ESTADOS: Record<Fotografia["estado"], string> = {
  carregada: "Carregada, falta validar",
  validada: "Validada",
  rejeitada: "Rejeitada",
};

export const NOMES_DAS_DIMENSOES: Record<NomeDaDimensao, string> = {
  espaco: "Espaço",
  area: "Área",
  cliente: "Cliente",
  direcao: "Direção",
};

export const ESTADOS_DA_DIMENSAO: Record<Dimensao["estado"], string> = {
  identificada: "Identificada",
  liberada_admin: "Liberada pelo admin",
  nao_identificada: "Não identificada",
};

export const NOMES_DAS_AREAS: Record<Area, string> = {
  juridico: "Jurídico",
  comercial: "Comercial",
  marketing: "Marketing",
  financeiro: "Financeiro",
  atendimento: "Atendimento",
};

export const NOMES_DAS_CATEGORIAS: Record<Categoria, string> = {
  em_todos: "No histórico, nas tarefas e no acervo",
  so_historico: "Só no histórico",
  fora_do_historico: "Fora do histórico",
  metadado_divergente: "Dado diferente do atual",
};

// o valor de uma dimensão como ela foi registrada; sem valor, só o estado conta
export function valorDaDimensao(nome: NomeDaDimensao, d: Dimensao): string {
  if (d.estado !== "identificada") return "";
  if (nome === "espaco") return d.espacoId ?? "";
  if (nome === "cliente") return d.clienteId ?? "";
  if (nome === "area") return (d.areas ?? []).map((a) => NOMES_DAS_AREAS[a]).join(", ");
  return d.restritaDirecao === true ? "Só direção" : "Toda a equipe";
}

// valor do histórico ou do atual na reconciliação: nulo é dito, texto aparece como veio
export function valorCru(v: unknown): string {
  if (v === null || v === undefined) return "nulo";
  if (typeof v === "string") return v;
  return JSON.stringify(v);
}
