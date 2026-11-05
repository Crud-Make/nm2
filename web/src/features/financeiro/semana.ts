const hojeSp = new Intl.DateTimeFormat("en-CA", { timeZone: "America/Sao_Paulo" });

function emUtc(iso: string): Date {
  return new Date(`${iso}T00:00:00Z`);
}

function paraIso(d: Date): string {
  return d.toISOString().slice(0, 10);
}

export function somarDias(dia: string, dias: number): string {
  const d = emUtc(dia);
  d.setUTCDate(d.getUTCDate() + dias);
  return paraIso(d);
}

// segunda-feira da semana do dia (a semana vai de segunda a domingo, critério 13)
export function segundaDaSemana(dia: string): string {
  const semana = emUtc(dia).getUTCDay();
  return somarDias(dia, semana === 0 ? -6 : 1 - semana);
}

export function hoje(agora: Date = new Date()): string {
  return hojeSp.format(agora);
}

const DIA_CURTO = ["dom", "seg", "ter", "qua", "qui", "sex", "sáb"];

export function diaDaSemana(dia: string): string {
  return DIA_CURTO[emUtc(dia).getUTCDay()] ?? "";
}
