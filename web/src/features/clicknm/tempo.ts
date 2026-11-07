// formatos do controle de tempo (055-G); o texto da duração quem interpreta é o servidor

// "2h 5m", "45m", "0m": o mesmo jeito que se digita no lançamento manual
export function formatarDuracao(segundos: number): string {
  const minutos = Math.floor(segundos / 60);
  const h = Math.floor(minutos / 60);
  const m = minutos % 60;
  if (h === 0) return `${m}m`;
  return m === 0 ? `${h}h` : `${h}h ${m}m`;
}

// o cronômetro correndo: 0:04:09, 12:30:00
export function formatarCorrendo(segundos: number): string {
  const s = Math.max(0, Math.floor(segundos));
  const h = Math.floor(s / 3600);
  const m = String(Math.floor((s % 3600) / 60)).padStart(2, "0");
  return `${h}:${m}:${String(s % 60).padStart(2, "0")}`;
}

export function segundosDesde(inicio: string, agora: number): number {
  return (agora - new Date(inicio).getTime()) / 1000;
}

const MAX_TAGS = 10;
const MAX_TAG = 40;

// tags separadas por vírgula; repetidas contam uma vez
export function lerTags(texto: string): { tags: string[]; erro?: string } {
  const tags = [
    ...new Set(
      texto
        .split(",")
        .map((t) => t.trim())
        .filter((t) => t !== ""),
    ),
  ];
  if (tags.length > MAX_TAGS) return { tags, erro: `Até ${MAX_TAGS} tags por lançamento.` };
  if (tags.some((t) => t.length > MAX_TAG)) {
    return { tags, erro: `Cada tag tem até ${MAX_TAG} caracteres.` };
  }
  return { tags };
}

// AAAA-MM-DD mais n dias, sem passar pelo fuso do navegador
export function somarDias(dia: string, n: number): string {
  const d = new Date(`${dia}T12:00:00Z`);
  d.setUTCDate(d.getUTCDate() + n);
  return d.toISOString().slice(0, 10);
}

const DIA_DA_SEMANA = ["dom", "seg", "ter", "qua", "qui", "sex", "sáb"];

// cabeçalho da folha: "seg 02/11"
export function rotuloDoDia(dia: string): string {
  const [, mes = "", d = ""] = dia.split("-");
  const semana = DIA_DA_SEMANA[new Date(`${dia}T12:00:00Z`).getUTCDay()] ?? "";
  return `${semana} ${d}/${mes}`;
}

// "02/11 a 08/11/2026"
export function rotuloDaSemana(dias: readonly string[]): string {
  const primeiro = dias[0];
  const ultimo = dias[dias.length - 1];
  if (primeiro === undefined || ultimo === undefined) return "";
  const [ano, mes, d] = ultimo.split("-");
  const [, mesIni, dIni] = primeiro.split("-");
  return `${dIni}/${mesIni} a ${d}/${mes}/${ano}`;
}
