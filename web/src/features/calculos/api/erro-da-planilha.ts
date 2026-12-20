import type { components } from "@/api/esquema";

export type Faltando = NonNullable<components["schemas"]["ProblemaDoCalculo"]["faltando"]>[number];

// o 422 diz onde mostrar: embaixo do campo, a frase do índice que falta ou perto do botão
export class ErroDaPlanilha extends Error {
  readonly campo: string | undefined;
  readonly faltando: Faltando[];

  constructor(mensagem: string, campo?: string, faltando: Faltando[] = []) {
    super(mensagem);
    this.campo = campo;
    this.faltando = faltando;
  }
}

function texto(corpo: object, chave: "detail" | "title" | "campo" | "motivo"): string | undefined {
  const valor: unknown = chave in corpo ? Reflect.get(corpo, chave) : undefined;
  return typeof valor === "string" && valor !== "" ? valor : undefined;
}

function ehFaltando(item: unknown): item is Faltando {
  if (typeof item !== "object" || item === null) return false;
  return "serie" in item && typeof item.serie === "string" && "meses" in item;
}

function faltandoDe(corpo: object): Faltando[] {
  const valor: unknown = "faltando" in corpo ? corpo.faltando : undefined;
  return Array.isArray(valor) ? valor.filter(ehFaltando) : [];
}

const POR_STATUS: Record<number, string> = {
  401: "A sessão expirou. Entre de novo para calcular.",
  404: "O processo escolhido não foi encontrado. Escolha outro ou calcule sem processo.",
  413: "O formulário passou do tamanho aceito. Tire linhas da lista e tente de novo.",
  429: "Muitos cálculos seguidos. Espere um minuto e tente de novo.",
};

export function erroDaPlanilha(status: number, corpo: unknown): ErroDaPlanilha {
  const obj = typeof corpo === "object" && corpo !== null ? corpo : {};
  if (status === 422 || status === 400) {
    const mensagem =
      texto(obj, "motivo") ??
      texto(obj, "detail") ??
      texto(obj, "title") ??
      "Confira o formulário.";
    return new ErroDaPlanilha(mensagem, texto(obj, "campo"), faltandoDe(obj));
  }
  return new ErroDaPlanilha(
    POR_STATUS[status] ?? "Não foi possível calcular agora. Tente de novo em instantes.",
  );
}
