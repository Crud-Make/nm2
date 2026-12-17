import { fimDe } from "../../datas";

// spec 081, item 2: cada audiência ocupa de início a término; as que se cruzam dividem a largura
export interface Disposicao<T> {
  item: T;
  inicio: number;
  fim: number;
  coluna: number;
  colunas: number;
}

function intervalo<T extends { dataHora: string; dataHoraFim?: string | null }>(a: T) {
  const inicio = new Date(a.dataHora).getTime();
  const fim = Math.max(new Date(fimDe(a)).getTime(), inicio + 15 * 60 * 1000);
  return { item: a, inicio, fim, coluna: 0, colunas: 1 };
}

// agrupa por blocos que se cruzam; em cada bloco, a primeira coluna livre
export function dispor<T extends { dataHora: string; dataHoraFim?: string | null }>(
  itens: T[],
): Disposicao<T>[] {
  const ordem = itens.map(intervalo).sort((a, b) => a.inicio - b.inicio || b.fim - a.fim);
  let bloco: Disposicao<T>[] = [];
  let fimDoBloco = -Infinity;
  const fechar = () => {
    const total = Math.max(1, ...bloco.map((d) => d.coluna + 1));
    for (const d of bloco) d.colunas = total;
    bloco = [];
  };
  for (const d of ordem) {
    if (d.inicio >= fimDoBloco) fechar();
    const ocupadas = new Set(bloco.filter((o) => o.fim > d.inicio).map((o) => o.coluna));
    while (ocupadas.has(d.coluna)) d.coluna += 1;
    bloco.push(d);
    fimDoBloco = Math.max(fimDoBloco, d.fim);
  }
  fechar();
  return ordem;
}
