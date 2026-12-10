import type { Nota } from "@/api/tipos";

import type { MensagemNoHistorico } from "./agrupamento";

export type ItemDoHistorico =
  | { tipo: "mensagem"; linha: MensagemNoHistorico }
  | { tipo: "nota"; nota: Nota };

// notas entram na ordem do tempo, antes da primeira mensagem mais nova que elas
export function intercalarNotas(
  linhas: MensagemNoHistorico[],
  notas: Nota[],
): ItemDoHistorico[] {
  const pendentes = notas.toSorted((a, b) =>
    a.criadaEm.localeCompare(b.criadaEm),
  );
  const itens: ItemDoHistorico[] = [];
  for (const linha of linhas) {
    while (
      pendentes[0] !== undefined &&
      pendentes[0].criadaEm <= linha.mensagem.enviadaEm
    ) {
      itens.push({ tipo: "nota", nota: pendentes.shift() as Nota });
    }
    itens.push({ tipo: "mensagem", linha });
  }
  return [
    ...itens,
    ...pendentes.map((nota): ItemDoHistorico => ({ tipo: "nota", nota })),
  ];
}
