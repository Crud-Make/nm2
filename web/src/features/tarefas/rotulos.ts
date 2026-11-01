import type { components } from "@/api/esquema";

export type Tarefa = components["schemas"]["Tarefa"];
export type StatusTarefa = components["schemas"]["StatusTarefa"];
export type PrioridadeTarefa = components["schemas"]["PrioridadeTarefa"];
export type ObservacaoTarefa = components["schemas"]["ObservacaoTarefa"];

export const PRIORIDADES: Record<PrioridadeTarefa, string> = {
  baixa: "Baixa",
  media: "Média",
  alta: "Alta",
  urgente: "Urgente",
};

export const CLASSE_PRIORIDADE: Record<PrioridadeTarefa, string> = {
  baixa: "bg-muted text-muted-foreground",
  media: "bg-primary/15 text-primary",
  alta: "bg-amber-500/15 text-amber-800 dark:text-amber-300",
  urgente: "bg-destructive text-white",
};

const LISTA: readonly PrioridadeTarefa[] = ["baixa", "media", "alta", "urgente"];

export function prioridadeDe(valor: string): PrioridadeTarefa {
  return LISTA.find((item) => item === valor) ?? "media";
}

const PRAZO = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "America/Sao_Paulo",
});

export function formatarPrazo(iso: string): string {
  return PRAZO.format(new Date(iso));
}

// o prazo digitado é horário de São Paulo; a API guarda o instante
export function prazoParaIso(local: string): string | undefined {
  if (local === "") return undefined;
  const comSegundos = local.length === 16 ? `${local}:00` : local;
  const data = new Date(`${comSegundos}-03:00`);
  return Number.isNaN(data.getTime()) ? undefined : data.toISOString();
}

const PARTES = new Intl.DateTimeFormat("en-CA", {
  timeZone: "America/Sao_Paulo",
  year: "numeric",
  month: "2-digit",
  day: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
});

export function prazoParaLocal(iso: string): string {
  const partes = PARTES.formatToParts(new Date(iso));
  const p = (tipo: Intl.DateTimeFormatPartTypes) =>
    partes.find((item) => item.type === tipo)?.value ?? "";
  return `${p("year")}-${p("month")}-${p("day")}T${p("hour")}:${p("minute")}`;
}
