import {
  carregarImagem,
  renderizarPagina,
  type FiltroDoScanner,
  type Rotacao,
} from "../../lib/conversores/imagem";

export interface Pagina {
  id: string;
  origem: HTMLCanvasElement;
  rotacao: Rotacao;
  filtro: FiltroDoScanner;
  previa: string;
}

const previaDe = (p: Pick<Pagina, "origem" | "rotacao" | "filtro">) =>
  renderizarPagina(p.origem, p.rotacao, p.filtro, 1000).toDataURL("image/jpeg", 0.82);

/** Abre cada foto como página; o que não é foto fica de fora e o nome volta para o aviso. */
export async function abrirFotos(lista: File[]): Promise<{ novas: Pagina[]; recusada?: string }> {
  const novas: Pagina[] = [];
  let recusada: string | undefined;
  for (const arquivo of lista) {
    if (!arquivo.type.startsWith("image/")) {
      recusada = arquivo.name;
      continue;
    }
    const origem = await carregarImagem(arquivo, 2400);
    const base = { origem, rotacao: 0 as Rotacao, filtro: "documento" as FiltroDoScanner };
    novas.push({ id: crypto.randomUUID(), ...base, previa: previaDe(base) });
  }
  return { novas, recusada };
}

export function comMudanca(
  ps: Pagina[],
  id: string,
  mudanca: Partial<Pick<Pagina, "rotacao" | "filtro">>,
): Pagina[] {
  return ps.map((p) => {
    if (p.id !== id) return p;
    const nova = { ...p, ...mudanca };
    return { ...nova, previa: previaDe(nova) };
  });
}
