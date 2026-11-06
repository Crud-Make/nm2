// "/" abre os prompts e "@" a Biblioteca: vale a palavra que o advogado está digitando no fim da instrução
export interface Gatilho {
  tipo: "/" | "@";
  busca: string;
  // onde o "/" ou o "@" começa; escolher troca daí em diante
  inicio: number;
}

const NO_FIM = /(^|\s)([/@])([^\s/@]{0,60})$/u;

export function gatilhoNoFim(texto: string): Gatilho | null {
  const achado = NO_FIM.exec(texto);
  if (achado === null) return null;
  const [, espaco = "", tipo, busca = ""] = achado;
  if (tipo !== "/" && tipo !== "@") return null;
  return { tipo, busca, inicio: achado.index + espaco.length };
}

// tira acento e caixa para o filtro dos prompts por nome
export const semAcento = (texto: string) =>
  texto
    .normalize("NFD")
    .replace(/\p{Diacritic}/gu, "")
    .toLowerCase();
