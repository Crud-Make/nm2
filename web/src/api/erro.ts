export class ErroDaApi extends Error {
  readonly status: number;
  // `title` do Problem Details; no 409 do assumir traz o nome de quem assumiu
  readonly titulo: string | undefined;

  constructor(status: number, titulo: string | undefined, operacao: string) {
    super(`${operacao}: status ${status}`);
    this.status = status;
    this.titulo = titulo;
  }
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

// devolve o corpo da resposta de sucesso ou lança ErroDaApi com o status e o title
export function exigir<T>({ data, error, response }: Resultado<T>, operacao: string): T {
  if (!response.ok || data === undefined) {
    throw new ErroDaApi(response.status, tituloDe(error), operacao);
  }
  return data;
}

export function ehStatus(erro: unknown, status: number): boolean {
  return erro instanceof ErroDaApi && erro.status === status;
}
