const DATA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "America/Sao_Paulo",
  dateStyle: "short",
});
const DATA_HORA = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "America/Sao_Paulo",
  dateStyle: "short",
  timeStyle: "short",
});
const REAL = new Intl.NumberFormat("pt-BR", {
  style: "currency",
  currency: "BRL",
});

export const dataCurta = (iso: string) => DATA.format(new Date(iso));
export const dataEHora = (iso: string) => DATA_HORA.format(new Date(iso));
// vencimento é data sem hora: meio-dia evita cair no dia anterior pelo fuso
export const dataSemHora = (dia: string) =>
  DATA.format(new Date(`${dia}T12:00:00Z`));
export const reais = (centavos: number) => REAL.format(centavos / 100);
