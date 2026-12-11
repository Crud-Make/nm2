// Data do contrato é dia civil em São Paulo; o prazo não é gravado (spec 038, critério 34).
const FUSO = "America/Sao_Paulo";

export interface PrazoInfo {
  diasRestantes: number | null;
  atrasado: boolean;
  semPrevisao: boolean;
}

export interface DadosDoPrazo {
  tipo: "administrativo" | "judicial";
  dataPrevistaPagamento?: string;
  dataMigracaoRpv?: string;
  prazoEsperadoDias: number;
}

const SEM_PREVISAO: PrazoInfo = {
  diasRestantes: null,
  atrasado: false,
  semPrevisao: true,
};

export function diaEmSaoPaulo(agora: Date): string {
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: FUSO,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  }).format(agora);
}

function ordinal(iso: string): number {
  const [ano, mes, dia] = iso.slice(0, 10).split("-").map(Number);
  return Math.floor(Date.UTC(ano ?? 0, (mes ?? 1) - 1, dia ?? 1) / 86_400_000);
}

export function diasDesde(dataIso: string, agora: Date): number {
  return ordinal(diaEmSaoPaulo(agora)) - ordinal(dataIso);
}

export function dataComDeslocamento(
  deltaDias: number,
  agora = new Date(),
): string {
  const [ano, mes, dia] = diaEmSaoPaulo(agora).split("-").map(Number);
  const data = new Date(
    Date.UTC(ano ?? 0, (mes ?? 1) - 1, (dia ?? 1) + deltaDias),
  );
  const mesTexto = String(data.getUTCMonth() + 1).padStart(2, "0");
  const diaTexto = String(data.getUTCDate()).padStart(2, "0");
  return `${data.getUTCFullYear()}-${mesTexto}-${diaTexto}`;
}

export function calcularPrazo(r: DadosDoPrazo, agora = new Date()): PrazoInfo {
  if (r.tipo === "administrativo")
    return prazoPelaData(r.dataPrevistaPagamento, agora);
  return prazoPelaMigracao(r.dataMigracaoRpv, r.prazoEsperadoDias, agora);
}

function prazoPelaData(data: string | undefined, agora: Date): PrazoInfo {
  if (data === undefined || data === "") return SEM_PREVISAO;
  const dias = diasDesde(data, agora);
  return { diasRestantes: -dias, atrasado: dias > 0, semPrevisao: false };
}

function prazoPelaMigracao(
  data: string | undefined,
  prazo: number,
  agora: Date,
): PrazoInfo {
  if (data === undefined || data === "") return SEM_PREVISAO;
  const restantes = prazo - diasDesde(data, agora);
  return {
    diasRestantes: restantes,
    atrasado: restantes < 0,
    semPrevisao: false,
  };
}

export function rotuloDoPrazo(prazo: PrazoInfo): string {
  if (prazo.semPrevisao || prazo.diasRestantes === null) return "sem previsão";
  if (prazo.atrasado) return `${Math.abs(prazo.diasRestantes)}d atrasado`;
  return `${prazo.diasRestantes}d restantes`;
}
