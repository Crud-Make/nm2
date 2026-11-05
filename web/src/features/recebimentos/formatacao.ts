const grupo = new Intl.NumberFormat("pt-BR");

export function dinheiro(centavos: number): string {
  const negativo = centavos < 0;
  const texto = String(Math.abs(Math.trunc(centavos))).padStart(3, "0");
  const inteiro = grupo.format(Number(texto.slice(0, -2)));
  return `${negativo ? "-" : ""}R$ ${inteiro},${texto.slice(-2)}`;
}

export function centavosDe(texto: string): number {
  return Number(texto.replace(/\D/g, "").slice(0, 15) || "0");
}
