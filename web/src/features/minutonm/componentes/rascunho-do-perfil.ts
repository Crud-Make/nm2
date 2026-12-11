import type {
  CamposPerfil,
  PerfilEscrita,
  PerfilEscritaEntrada,
} from "../api/perfis";

type Formalidade = CamposPerfil["formalidade"];
type Extensao = CamposPerfil["extensao"];

export const FORMALIDADES: Record<Formalidade, string> = {
  formal: "Formal",
  equilibrada: "Equilibrada",
  simples: "Simples",
};

export const EXTENSOES: Record<Extensao, string> = {
  concisa: "Concisa",
  media: "Média",
  detalhada: "Detalhada",
};

// o formulário guarda as expressões como texto, uma por linha
export interface Rascunho {
  nome: string;
  tom: string;
  formalidade: Formalidade;
  extensao: Extensao;
  estrutura: string;
  usar: string;
  evitar: string;
  pecaIds: string[];
}

export const MAXIMO_DE_PECAS = 10;
const MAXIMO_DE_EXPRESSOES = 30;
const TAMANHO_DA_EXPRESSAO = 120;

export const RASCUNHO_VAZIO: Rascunho = {
  nome: "",
  tom: "",
  formalidade: "formal",
  extensao: "media",
  estrutura: "",
  usar: "",
  evitar: "",
  pecaIds: [],
};

export function rascunhoDosCampos(
  campos: CamposPerfil,
  nome: string,
  pecaIds: string[],
): Rascunho {
  return {
    nome,
    tom: campos.tom,
    formalidade: campos.formalidade,
    extensao: campos.extensao,
    estrutura: campos.estrutura ?? "",
    usar: (campos.usar ?? []).join("\n"),
    evitar: (campos.evitar ?? []).join("\n"),
    pecaIds,
  };
}

export const rascunhoDoPerfil = (perfil: PerfilEscrita): Rascunho =>
  rascunhoDosCampos(perfil.campos, perfil.nome, perfil.pecaIds);

const linhas = (texto: string) =>
  texto
    .split("\n")
    .map((l) => l.trim())
    .filter((l) => l !== "");

export function entradaDoRascunho(r: Rascunho): PerfilEscritaEntrada {
  const estrutura = r.estrutura.trim();
  return {
    nome: r.nome.trim(),
    campos: {
      tom: r.tom.trim(),
      formalidade: r.formalidade,
      extensao: r.extensao,
      ...(estrutura === "" ? {} : { estrutura }),
      usar: linhas(r.usar),
      evitar: linhas(r.evitar),
    },
    pecaIds: r.pecaIds,
  };
}

function problemaDasExpressoes(
  texto: string,
  rotulo: string,
): string | undefined {
  const lista = linhas(texto);
  if (lista.length > MAXIMO_DE_EXPRESSOES) {
    return `${rotulo}: no máximo ${MAXIMO_DE_EXPRESSOES} expressões.`;
  }
  if (lista.some((l) => l.length > TAMANHO_DA_EXPRESSAO)) {
    return `${rotulo}: cada expressão até ${TAMANHO_DA_EXPRESSAO} caracteres.`;
  }
  return undefined;
}

// o que impede salvar, dito em uma frase; undefined = pode salvar
export function problemaDoRascunho(r: Rascunho): string | undefined {
  if (r.nome.trim() === "") return "Dê um nome ao perfil.";
  if (r.tom.trim() === "") return "Descreva o tom.";
  return (
    problemaDasExpressoes(r.usar, "Expressões a usar") ??
    problemaDasExpressoes(r.evitar, "Expressões a evitar")
  );
}
