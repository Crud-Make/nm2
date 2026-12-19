export type Visao = "semana" | "mes" | "lista";

export function somarDias(data: Date, dias: number) {
  const nova = new Date(data);
  nova.setDate(nova.getDate() + dias);
  return nova;
}

export function inicioDoDia(data: Date) {
  return new Date(data.getFullYear(), data.getMonth(), data.getDate());
}

// a semana começa no domingo, como no NM ONE (startOfWeek com ptBR)
export function inicioDaSemana(data: Date) {
  return somarDias(inicioDoDia(data), -data.getDay());
}

export function mesmoDia(a: Date, b: Date) {
  return inicioDoDia(a).getTime() === inicioDoDia(b).getTime();
}

// Semana: a semana; Mês: o mês; Lista: o mês e o seguinte
export function intervalo(visao: Visao, data: Date): { de: Date; ate: Date } {
  if (visao === "semana") {
    const de = inicioDaSemana(data);
    return { de, ate: somarDias(de, 7) };
  }
  const meses = visao === "mes" ? 1 : 2;
  return {
    de: new Date(data.getFullYear(), data.getMonth(), 1),
    ate: new Date(data.getFullYear(), data.getMonth() + meses, 1),
  };
}

export function andar(visao: Visao, data: Date, sentido: 1 | -1) {
  if (visao === "semana") return somarDias(data, 7 * sentido);
  return new Date(data.getFullYear(), data.getMonth() + sentido, 1);
}

const fmt = (opcoes: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat("pt-BR", opcoes);
const diaMesAno = fmt({ day: "numeric", month: "long", year: "numeric" });
const diaMesCurto = fmt({ day: "numeric", month: "short" });
const diaMesAnoCurto = fmt({ day: "numeric", month: "short", year: "numeric" });
const mesAno = fmt({ month: "long", year: "numeric" });

const semPonto = (texto: string) => texto.replaceAll(".", "");

export function periodo(visao: Visao, data: Date) {
  if (visao !== "semana") return mesAno.format(data);
  const ini = inicioDaSemana(data);
  const fim = somarDias(ini, 6);
  if (ini.getMonth() === fim.getMonth()) return `${ini.getDate()} – ${diaMesAno.format(fim)}`;
  return semPonto(`${diaMesCurto.format(ini)} – ${diaMesAnoCurto.format(fim)}`);
}

export const hora = fmt({ hour: "2-digit", minute: "2-digit" });
export const diaEHora = fmt({
  day: "2-digit",
  month: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
});
export const diaDaSemana = fmt({ weekday: "short" });
export const diaCompleto = fmt({ weekday: "long", day: "numeric", month: "long" });
