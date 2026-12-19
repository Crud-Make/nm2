// CPF do contato (spec 026, cenário 11): a tela confere os dígitos antes de mandar; o servidor confere de novo (400)

export const CPF_MAX = 20;

export const soDigitos = (texto: string) => texto.replace(/\D/g, "");

function digitoVerificador(base: string): number {
  const peso = base.length + 1;
  const soma = Array.from(base).reduce(
    (total, d, i) => total + Number(d) * (peso - i),
    0,
  );
  const resto = (soma * 10) % 11;
  return resto === 10 ? 0 : resto;
}

// 11 dígitos, não todos iguais, e os dois verificadores batendo
export function cpfValido(texto: string): boolean {
  const cpf = soDigitos(texto);
  if (cpf.length !== 11 || /^(\d)\1{10}$/.test(cpf)) return false;
  const primeiro = digitoVerificador(cpf.slice(0, 9));
  const segundo = digitoVerificador(cpf.slice(0, 10));
  return cpf.endsWith(`${primeiro}${segundo}`);
}

// a tela só conhece os 2 últimos dígitos
export const cpfMascarado = (final: string) => `•••.•••.•••-${final}`;
