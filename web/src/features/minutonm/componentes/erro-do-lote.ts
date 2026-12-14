import { ehStatus } from "@/api/erro";

import { detalheDoErro } from "../api/problema";

// o detail do servidor (o motivo legível) vale mais; sem ele, a frase da tela para o status
export function mensagemDoErroDoLote(
  erro: unknown,
  generica: string,
  porStatus: Record<number, string> = {},
): string {
  if (ehStatus(erro, 429))
    return "Muitos pedidos seguidos. Espere um minuto e tente de novo.";
  const detalhe = detalheDoErro(erro);
  if (detalhe !== undefined) return detalhe;
  if (ehStatus(erro, 413)) return "O arquivo passou do tamanho aceito (2 MB).";
  const status = Object.keys(porStatus)
    .map(Number)
    .find((s) => ehStatus(erro, s));
  return status === undefined ? generica : (porStatus[status] ?? generica);
}
