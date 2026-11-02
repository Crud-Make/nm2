const reais = new Intl.NumberFormat("pt-BR", { style: "currency", currency: "BRL" });

export function emReais(centavos: number): string {
  return reais.format(centavos / 100);
}

// "2026-11-03" -> "03/11"; a data já vem do Go no dia de America/Sao_Paulo
export function diaEMes(data: string): string {
  const [, mes, dia] = data.split("-");
  return `${dia}/${mes}`;
}

export function dataBr(data: string): string {
  const [ano, mes, dia] = data.split("-");
  return `${dia}/${mes}/${ano}`;
}

// mais azul, mais dinheiro: opacidade do fundo proporcional ao maior dia do mês
export function intensidade(aberto: number, maior: number): number {
  if (maior <= 0 || aberto <= 0) return 0;
  return Math.round((0.15 + 0.6 * (aberto / maior)) * 100) / 100;
}
