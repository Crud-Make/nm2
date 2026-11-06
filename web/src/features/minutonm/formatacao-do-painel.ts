// mês do painel: "AAAA-MM" (spec 056-G), em America/Sao_Paulo

export function mesCorrente(agora: Date = new Date()): string {
  const partes = new Intl.DateTimeFormat("en-CA", {
    timeZone: "America/Sao_Paulo",
    year: "numeric",
    month: "2-digit",
  }).formatToParts(agora);
  const ano = partes.find((p) => p.type === "year")?.value ?? "";
  const mes = partes.find((p) => p.type === "month")?.value ?? "";
  return `${ano}-${mes}`;
}

export function somarMes(mes: string, delta: number): string {
  const [ano = 0, m = 1] = mes.split("-").map(Number);
  const indice = ano * 12 + (m - 1) + delta;
  return `${Math.floor(indice / 12)}-${String((indice % 12) + 1).padStart(2, "0")}`;
}

const nomeDoMes = new Intl.DateTimeFormat("pt-BR", {
  month: "long",
  year: "numeric",
  timeZone: "UTC",
});

// "2026-11" → "novembro de 2026"
export function rotuloDoMes(mes: string): string {
  return nomeDoMes.format(new Date(`${mes}-15T12:00:00Z`));
}

const inteiro = new Intl.NumberFormat("pt-BR");
const umaCasa = new Intl.NumberFormat("pt-BR", { maximumFractionDigits: 1 });

export const formatarQuantidade = (n: number) => inteiro.format(n);

// tempo médio do pedido até a minuta pronta, em minutos; sem minuta pronta o servidor não manda
export function formatarTempoMedio(segundos: number | undefined): string {
  if (segundos === undefined) return "—";
  if (segundos < 60) return "menos de 1 min";
  return `${umaCasa.format(segundos / 60)} min`;
}
