// número digitado em campo de texto, no jeito brasileiro: "1.500" é mil e quinhentos; ponto que não separa milhar é decimal ("12.5")
export function lerNumeroDigitado(texto: string): number | undefined {
  const limpo = texto.trim();
  if (/^-?(\d{1,3}(\.\d{3})+|\d+),\d*$|^-?[1-9]\d{0,2}(\.\d{3})+$/.test(limpo))
    return Number(limpo.replaceAll(".", "").replace(",", "."));
  return /^-?\d+(\.\d+)?$/.test(limpo) ? Number(limpo) : undefined;
}
