// NNNNNNN-DD.AAAA.J.TR.OOOO; número que não tem 20 dígitos aparece como veio
export function formatarCnj(numero: string): string {
  const m = /^(\d{7})(\d{2})(\d{4})(\d)(\d{2})(\d{4})$/.exec(numero);
  return m === null
    ? numero
    : `${m[1]}-${m[2]}.${m[3]}.${m[4]}.${m[5]}.${m[6]}`;
}

const dataEHora = new Intl.DateTimeFormat("pt-BR", {
  day: "2-digit",
  month: "2-digit",
  hour: "2-digit",
  minute: "2-digit",
});

export function horario(iso: string): string {
  return dataEHora.format(new Date(iso));
}

// data do contrato (aaaa-mm-dd) sem passar por fuso
export function dataBr(data: string): string {
  const [ano, mes, dia] = data.split("-");
  return `${dia}/${mes}/${ano}`;
}
