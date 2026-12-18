// peça a partir de uma movimentação: os 5 parâmetros do endereço (spec 034, cenário 25)
export interface OrigemDaPeca {
  movimentacao?: string;
  processo?: string;
  cliente?: string;
  assunto?: string;
  numero?: string;
  // link do Caco do chat ao terminar de redigir: abre o documento no editor (spec 090)
  documento?: string;
}

function texto(valor: unknown): string | undefined {
  return typeof valor === "string" && valor !== "" ? valor : undefined;
}

export function validarOrigemDaPeca(busca: Record<string, unknown>): OrigemDaPeca {
  return {
    movimentacao: texto(busca.movimentacao),
    processo: texto(busca.processo),
    cliente: texto(busca.cliente),
    assunto: texto(busca.assunto),
    numero: texto(busca.numero),
    documento: texto(busca.documento),
  };
}
