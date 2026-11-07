import type { components } from "@/api/esquema";

import { formatarDuracao, rotuloDoDia } from "../../tempo";

type Folha = components["schemas"]["FolhaDeHoras"];
type Linha = Folha["linhas"][number];

const horas = (seg: number) => (seg === 0 ? "—" : formatarDuracao(seg));

// linhas por tarefa, colunas de segunda a domingo, totais embaixo e à direita
export function TabelaDaFolha(p: { folha: Folha; aoAbrirTarefa: (id: string) => void }) {
  const { folha } = p;
  return (
    <table className="w-full text-[13px]">
      <thead>
        <tr className="border-b text-left text-xs text-muted-foreground">
          <th className="py-2 font-normal">Tarefa</th>
          {folha.dias.map((d) => (
            <th key={d} className="px-2 py-2 text-right font-normal whitespace-nowrap">
              {rotuloDoDia(d)}
            </th>
          ))}
          <th className="py-2 pl-2 text-right font-normal">Total</th>
        </tr>
      </thead>
      <tbody>
        {folha.linhas.map((l) => (
          <LinhaDaFolha key={l.tarefa.id} linha={l} dias={folha.dias} aoAbrir={p.aoAbrirTarefa} />
        ))}
      </tbody>
      <RodapeDaFolha folha={folha} />
    </table>
  );
}

function LinhaDaFolha(p: { linha: Linha; dias: string[]; aoAbrir: (id: string) => void }) {
  const { linha } = p;
  return (
    <tr className="border-b">
      <td className="max-w-80 py-1.5">
        <button
          type="button"
          onClick={() => p.aoAbrir(linha.tarefa.id)}
          className="block w-full truncate text-left hover:underline"
        >
          {linha.tarefa.descricao}
        </button>
      </td>
      {linha.segundosPorDia.map((s, i) => (
        <td key={p.dias[i] ?? i} className="px-2 py-1.5 text-right tabular-nums">
          {horas(s)}
        </td>
      ))}
      <td className="py-1.5 pl-2 text-right font-medium tabular-nums">
        {formatarDuracao(linha.totalSeg)}
      </td>
    </tr>
  );
}

function RodapeDaFolha({ folha }: { folha: Folha }) {
  return (
    <tfoot>
      <tr className="font-medium">
        <td className="py-2">Total do dia</td>
        {folha.totaisPorDia.map((s, i) => (
          <td key={folha.dias[i] ?? i} className="px-2 py-2 text-right tabular-nums">
            {horas(s)}
          </td>
        ))}
        <td className="py-2 pl-2 text-right tabular-nums">{formatarDuracao(folha.totalSeg)}</td>
      </tr>
    </tfoot>
  );
}
