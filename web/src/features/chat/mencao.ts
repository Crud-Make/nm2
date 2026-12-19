// Lista do @ no composer (spec 074, item 9): o servidor confere quem está na conversa (chat/mencoes.go).

export interface OpcaoDeMencao {
  id: string;
  rotulo: string;
  // o que entra no texto depois do @
  marca: string;
}

export const TODOS: OpcaoDeMencao = {
  id: "todos",
  rotulo: "todos (avisa a conversa inteira)",
  marca: "todos",
};

// "@ana" antes do cursor, no começo ou depois de espaço; undefined quando o cursor não está numa menção.
export function consultaDoArroba(
  texto: string,
  cursor: number,
): { inicio: number; termo: string } | undefined {
  const antes = texto.slice(0, cursor);
  const achado = /(^|\s)@([\p{L}\p{N}]*)$/u.exec(antes);
  if (!achado) return undefined;
  const termo = achado[2] ?? "";
  return { inicio: cursor - termo.length - 1, termo };
}

const semAcento = (s: string) =>
  s
    .normalize("NFD")
    .replace(/\p{Diacritic}/gu, "")
    .toLowerCase();

const primeiroNome = (nome: string) => nome.trim().split(/\s+/)[0] ?? "";

// pessoas (menos eu) cujo nome começa ou tem palavra começando pelo termo, e o @todos; no máximo 8
export function opcoesDoArroba(
  pessoas: { id: string; nome: string }[],
  termo: string,
  euId: string,
): OpcaoDeMencao[] {
  const t = semAcento(termo);
  const casa = (rotulo: string) =>
    semAcento(rotulo)
      .split(/\s+/)
      .some((p) => p.startsWith(t));
  const nomes = pessoas
    .filter((p) => p.id !== euId && primeiroNome(p.nome) !== "" && casa(p.nome))
    .map((p) => ({ id: p.id, rotulo: p.nome, marca: primeiroNome(p.nome) }));
  return [...nomes, ...(casa("todos") ? [TODOS] : [])].slice(0, 8);
}

// troca "@ter" por "@Primeiro " e devolve o texto e a nova posição do cursor
export function inserirMencao(
  texto: string,
  inicio: number,
  cursor: number,
  opcao: OpcaoDeMencao,
): { texto: string; cursor: number } {
  const marca = `@${opcao.marca} `;
  return {
    texto: texto.slice(0, inicio) + marca + texto.slice(cursor),
    cursor: inicio + marca.length,
  };
}
