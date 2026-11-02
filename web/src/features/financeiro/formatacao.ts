const grupo = new Intl.NumberFormat("pt-BR");
const diaSp = new Intl.DateTimeFormat("pt-BR", {
  timeZone: "America/Sao_Paulo",
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
});

// centavos inteiros; o R$ é máscara, sem dividir o valor em float
export function dinheiro(centavos: number): string {
  const negativo = centavos < 0;
  const texto = String(Math.abs(Math.trunc(centavos))).padStart(3, "0");
  const inteiro = grupo.format(Number(texto.slice(0, -2)));
  return `${negativo ? "-" : ""}R$ ${inteiro},${texto.slice(-2)}`;
}

export function dataBr(iso: string): string {
  const [ano, mes, dia] = iso.slice(0, 10).split("-");
  if (ano === undefined || mes === undefined || dia === undefined) return iso;
  return `${dia}/${mes}/${ano}`;
}

export function diaDoPagamento(iso: string): string {
  return diaSp.format(new Date(iso));
}

export function recebido(parcelas: readonly { situacao: string; valorCentavos: number }[]): number {
  let soma = 0;
  for (const p of parcelas) if (p.situacao === "paga") soma += p.valorCentavos;
  return soma;
}

export function contarVencidas(parcelas: readonly { vencida: boolean }[]): number {
  let n = 0;
  for (const p of parcelas) if (p.vencida) n += 1;
  return n;
}

export function percentual(parte: number, total: number): number {
  if (total <= 0) return 0;
  return Math.trunc((parte * 100) / total);
}

// "2026-11-03" -> "03/11"; a data já vem do Go no dia de America/Sao_Paulo
export function diaEMes(data: string): string {
  const [, mes, dia] = data.split("-");
  return `${dia}/${mes}`;
}

// mais azul, mais dinheiro: opacidade do fundo proporcional ao maior dia do mês
export function intensidade(aberto: number, maior: number): number {
  if (maior <= 0 || aberto <= 0) return 0;
  return Math.round((0.15 + 0.6 * (aberto / maior)) * 100) / 100;
}
