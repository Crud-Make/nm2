const HORA = new Intl.DateTimeFormat("pt-BR", {
  hour: "2-digit",
  minute: "2-digit",
  hour12: false,
  timeZone: "America/Sao_Paulo",
});
const DIA_SEMANA = new Intl.DateTimeFormat("pt-BR", {
  weekday: "short",
  timeZone: "UTC",
});
const DIA_HORA = new Intl.DateTimeFormat("pt-BR", {
  weekday: "short",
  timeZone: "America/Sao_Paulo",
});

export function hora(iso: string | number): string {
  return HORA.format(new Date(iso));
}

function semPonto(texto: string): string {
  return texto.replaceAll(".", "");
}

// "2026-12-17" -> "qui"
export function diaDaSemana(data: string): string {
  return semPonto(DIA_SEMANA.format(new Date(`${data.slice(0, 10)}T12:00:00Z`)));
}

// "2026-12-17" -> "17/12"
export function diaMes(data: string): string {
  const [, mes, dia] = data.slice(0, 10).split("-");
  return `${dia}/${mes}`;
}

// dia da semana de um instante, no fuso do escritório
export function diaDaSemanaDe(iso: string): string {
  return semPonto(DIA_HORA.format(new Date(iso)));
}

export function plural(n: number, um: string, varios: string): string {
  return `${n} ${n === 1 ? um : varios}`;
}
