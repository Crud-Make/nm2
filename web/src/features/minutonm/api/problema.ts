import { ErroDaApi } from "@/api/erro";

// o `detail` do Problem Details diz o motivo legível (ex.: "sobrou dado pessoal no texto; confira…")
export class ErroComDetalhe extends ErroDaApi {
  readonly detalhe: string | undefined;
  constructor(
    status: number,
    detalhe: string | undefined,
    operacao: string,
    titulo?: string,
  ) {
    super(status, titulo, operacao);
    this.detalhe = detalhe;
  }
}

export function detalheDe(erro: unknown): string | undefined {
  if (typeof erro === "object" && erro !== null && "detail" in erro) {
    return typeof erro.detail === "string" ? erro.detail : undefined;
  }
  return undefined;
}

interface Resultado<T> {
  data?: T;
  error?: unknown;
  response: Response;
}

function tituloDe(erro: unknown): string | undefined {
  if (typeof erro === "object" && erro !== null && "title" in erro) {
    return typeof erro.title === "string" ? erro.title : undefined;
  }
  return undefined;
}

export function exigirComDetalhe<T>(
  { data, error, response }: Resultado<T>,
  operacao: string,
): T {
  if (!response.ok || data === undefined) {
    throw new ErroComDetalhe(
      response.status,
      detalheDe(error),
      operacao,
      tituloDe(error),
    );
  }
  return data;
}

export function detalheDoErro(erro: unknown): string | undefined {
  return erro instanceof ErroComDetalhe ? erro.detalhe : undefined;
}
