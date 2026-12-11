import type { MotivoPerda } from "./api/funil";

const MS_DIA = 86_400_000;
const DIAS_PARADO = 7;

// mesma conta do NM ONE: dias corridos desde a troca, não o calendário
export function diasNaEtapa(desde: string, agora = Date.now()): number {
  const instante = Date.parse(desde);
  if (Number.isNaN(instante)) return 0;
  const dias = Math.floor((agora - instante) / MS_DIA);
  return dias < 0 ? 0 : dias;
}

export function rotuloDosDias(dias: number): string {
  return dias === 0 ? "hoje" : `${dias}d`;
}

export function paradoHaDias(dias: number, chave: string): boolean {
  return dias >= DIAS_PARADO && chave !== "fechamento";
}

export function iniciais(nome: string): string {
  const partes = nome
    .trim()
    .split(/\s+/)
    .filter((parte) => parte !== "")
    .slice(0, 2);
  if (partes.length === 0) return "?";
  return partes.map((parte) => parte.charAt(0).toUpperCase()).join("");
}

export function primeiroNome(nome: string): string {
  const [primeiro] = nome.trim().split(/\s+/);
  return primeiro ?? "";
}

// tom 1 a 5 pela posição; da 6ª em diante repete o 5 (spec 036, item 3)
const TOM = [
  "var(--funil-1)",
  "var(--funil-2)",
  "var(--funil-3)",
  "var(--funil-4)",
  "var(--funil-5)",
] as const;

export function tomDaColuna(indice: number): string {
  return TOM[Math.min(Math.max(indice, 0), TOM.length - 1)] ?? TOM[4];
}

// rótulos dos motivos padrão para o cartão; o pedido de motivo lê a lista do escritório (useMotivos)
export const MOTIVOS: Record<MotivoPerda, string | undefined> = {
  preco: "Preço",
  outro_escritorio: "Escolheu outro escritório",
  sem_dinheiro: "Sem dinheiro agora",
  momento: "Momento errado",
  parou_de_responder: "Parou de responder",
  nao_atendemos: "Não atendemos esse caso",
  desistiu: "Desistiu",
  sem_direito: "Não tinha direito",
  prazo_perdido: "Prazo já perdido",
  outro: "Outro",
};
