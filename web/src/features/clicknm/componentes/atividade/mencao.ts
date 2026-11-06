import type { Membro } from "../../api/tipos";

// "@ana" logo antes do cursor: o termo digitado e onde o "@" começa
export function termoDaMencao(texto: string, cursor: number) {
  const m = /(^|\s)@([\p{L}\p{N}]*)$/u.exec(texto.slice(0, cursor));
  if (m === null) return undefined;
  const termo = m[2] ?? "";
  return { inicio: cursor - termo.length - 1, termo };
}

const semAcento = (s: string) => s.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();

export function quemCombina(equipe: readonly Membro[], termo: string): Membro[] {
  const t = semAcento(termo);
  return equipe.filter((p) => semAcento(p.nome).includes(t)).slice(0, 6);
}

export function inserirMencao(texto: string, inicio: number, cursor: number, nome: string) {
  const novo = `${texto.slice(0, inicio)}@${nome} ${texto.slice(cursor)}`;
  return { texto: novo, cursor: inicio + nome.length + 2 };
}

// só vale a menção cujo "@Nome" continua no texto
export function mencionadosNoTexto(
  texto: string,
  ids: readonly string[],
  equipe: readonly Membro[],
) {
  return ids.filter((id) => {
    const nome = equipe.find((p) => p.id === id)?.nome;
    return nome !== undefined && texto.includes(`@${nome}`);
  });
}
