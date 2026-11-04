// máscara do /track: sempre +55, DDD e número (até 11 dígitos depois do 55)
export function mascararWhatsapp(digitado: string): string {
  let d = digitado.replace(/\D/g, "");
  if (d.startsWith("55")) d = d.slice(2);
  d = d.slice(0, 11);
  if (d.length === 0) return "";
  if (d.length <= 2) return `+55 (${d}`;
  const meio = d.length > 10 ? 7 : 6;
  if (d.length <= meio) return `+55 (${d.slice(0, 2)}) ${d.slice(2)}`;
  return `+55 (${d.slice(0, 2)}) ${d.slice(2, meio)}-${d.slice(meio)}`;
}
