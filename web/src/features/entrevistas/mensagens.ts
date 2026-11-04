import { ErroDaApi, ehStatus } from "@/api/erro";

export function mensagemDoLink(erro: unknown): string {
  if (ehStatus(erro, 404)) {
    return "Este link não vale mais. Peça um novo à equipe do escritório.";
  }
  if (ehStatus(erro, 429)) return "Muitas tentativas a partir daqui. Espere e tente de novo.";
  return "Não foi possível abrir o link. Confira a conexão e tente de novo.";
}

export function mensagemDoEnvio(erro: unknown): string {
  if (
    erro instanceof ErroDaApi &&
    erro.titulo !== undefined &&
    [413, 422, 429].includes(erro.status)
  ) {
    return erro.titulo;
  }
  if (ehStatus(erro, 404)) {
    return "Este link não vale mais. Peça um novo à equipe do escritório.";
  }
  if (ehStatus(erro, 413)) return "A foto passa de 8 MB. Envie uma menor.";
  if (ehStatus(erro, 422)) return "Envie uma foto JPEG, PNG ou HEIC de até 8 MB.";
  if (ehStatus(erro, 429)) return "Muitas fotos enviadas. Espere uma hora e tente de novo.";
  return "Não foi possível enviar a foto. Tente de novo.";
}

export function mensagemDaDecisao(erro: unknown): string {
  if (
    erro instanceof ErroDaApi &&
    erro.titulo !== undefined &&
    [403, 409, 422].includes(erro.status)
  ) {
    return erro.titulo;
  }
  return "Não foi possível registrar a decisão. Tente de novo.";
}

// title do Problem Details quando o servidor explica (409 do convite orienta a criar o template)
export function mensagemDaAcao(erro: unknown, padrao: string): string {
  if (
    erro instanceof ErroDaApi &&
    erro.titulo !== undefined &&
    [403, 409, 413, 422, 429].includes(erro.status)
  ) {
    return erro.titulo;
  }
  return padrao;
}
