import type { Funcao } from "./api/funcoes";

// o que muda junto, pelo dependeDe do catálogo, antes de mandar o PUT (spec 055-A2, item 2)
export function vaoJunto(funcoes: readonly Funcao[], chave: string, ligar: boolean): Funcao[] {
  if (ligar) {
    const alvo = funcoes.find((f) => f.chave === chave);
    return funcoes.filter((f) => !f.ligada && (alvo?.dependeDe.includes(f.chave) ?? false));
  }
  return funcoes.filter((f) => f.ligada && f.dependeDe.includes(chave));
}

// o aviso depois do PUT vem da resposta, que é quem manda
export function textoDaCascata(
  funcoes: readonly Funcao[],
  ligou: readonly string[] = [],
  desligou: readonly string[] = [],
): string | undefined {
  const nome = (chave: string) => funcoes.find((f) => f.chave === chave)?.nome ?? chave;
  const partes = [];
  if (ligou.length > 0) partes.push(`Ligou também: ${ligou.map(nome).join(", ")}.`);
  if (desligou.length > 0) partes.push(`Desligou também: ${desligou.map(nome).join(", ")}.`);
  return partes.length > 0 ? partes.join(" ") : undefined;
}
