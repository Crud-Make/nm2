import type { PontoDaSerie } from "../api/painel";
import { dataBr, dinheiro } from "../formatacao";
import { GraficoDeDesempenho } from "./grafico-de-desempenho";

// entrou x previsto dos últimos períodos: o gráfico em SVG próprio (sem dependência nova) e a tabela com os valores
export function SerieDoPainel({ serie }: { serie: PontoDaSerie[] }) {
  if (serie.length === 0) {
    return <p className="text-sm text-muted-foreground">Sem períodos anteriores para comparar.</p>;
  }
  return (
    <div className="flex flex-col gap-3">
      <GraficoDeDesempenho serie={serie} />
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b border-border text-left text-xs text-muted-foreground">
            <th className="py-1 font-normal">Período</th>
            <th className="py-1 text-right font-normal">Entrou</th>
            <th className="py-1 text-right font-normal">Previsto</th>
          </tr>
        </thead>
        <tbody>
          {serie.map((p) => (
            <tr key={p.inicio} className="border-b border-border last:border-b-0">
              <td className="py-1.5 tabular-nums">
                {dataBr(p.inicio)} a {dataBr(p.fim)}
              </td>
              <td className="py-1.5 text-right tabular-nums">{dinheiro(p.entrouCentavos)}</td>
              <td className="py-1.5 text-right text-muted-foreground tabular-nums">
                {dinheiro(p.previstoCentavos)}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
