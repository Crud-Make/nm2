import { formatarCusto } from "../formatacao";
import {
  formatarQuantidade,
  formatarTempoMedio,
} from "../formatacao-do-painel";
import type { PainelUso, UsoDoAdvogado } from "../api/painel";

const QUANTIDADES = [
  { campo: "minutas", rotulo: "Minutas" },
  { campo: "chats", rotulo: "Chats" },
  { campo: "analises", rotulo: "Análises" },
  { campo: "exportadas", rotulo: "Exportadas" },
  { campo: "descartadas", rotulo: "Descartadas" },
  { campo: "revisoes", rotulo: "Revisões" },
] as const;

// os números do mês lado a lado, separados por divisor fino; custo e tempo médio no fim
export function TotalDoMes({ total }: { total: PainelUso }) {
  const itens = [
    ...QUANTIDADES.map(({ campo, rotulo }) => ({
      rotulo,
      valor: formatarQuantidade(total[campo]),
    })),
    { rotulo: "Custo", valor: formatarCusto(total.custoCentavos) },
    { rotulo: "Tempo médio", valor: formatarTempoMedio(total.tempoMedioSeg) },
  ];
  return (
    <dl className="grid grid-cols-2 gap-px overflow-hidden rounded-lg border border-border bg-border sm:grid-cols-4">
      {itens.map(({ rotulo, valor }) => (
        <div key={rotulo} className="bg-card px-3 py-2">
          <dt className="text-xs text-muted-foreground">{rotulo}</dt>
          <dd className="text-base font-semibold tabular-nums">{valor}</dd>
        </div>
      ))}
    </dl>
  );
}

// "Você usou X de 100 minutas do plano do MinutaIA" (spec 056, item 28)
export function UsoDoPlano({
  minutas,
  plano,
}: {
  minutas: number;
  plano: number;
}) {
  return (
    <p className="text-sm text-texto-2">
      Você usou{" "}
      <span className="font-semibold text-foreground tabular-nums">
        {minutas}
      </span>{" "}
      de <span className="tabular-nums">{plano}</span> minutas do plano do
      MinutaIA.
    </p>
  );
}

const celula = "px-2 py-1.5 text-right tabular-nums";

// uma linha por advogado, do maior custo para o menor (a ordem vem do servidor)
export function TabelaPorAdvogado({
  advogados,
}: {
  advogados: UsoDoAdvogado[];
}) {
  return (
    <div className="overflow-x-auto">
      <table className="w-full min-w-[720px] border-collapse text-sm">
        <CabecalhoDaTabela />
        <tbody className="divide-y divide-border">
          {advogados.map((a) => (
            <tr key={a.advogadoId}>
              <th scope="row" className="px-2 py-1.5 text-left font-medium">
                {a.nome}
              </th>
              {QUANTIDADES.map(({ campo }) => (
                <td key={campo} className={celula}>
                  {formatarQuantidade(a[campo])}
                </td>
              ))}
              <td className={celula}>{formatarCusto(a.custoCentavos)}</td>
              <td className={celula}>{formatarTempoMedio(a.tempoMedioSeg)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function CabecalhoDaTabela() {
  return (
    <thead>
      <tr className="border-b border-border text-xs text-muted-foreground">
        <th scope="col" className="px-2 py-1.5 text-left font-medium">
          Advogado
        </th>
        {QUANTIDADES.map(({ rotulo }) => (
          <th key={rotulo} scope="col" className={`${celula} font-medium`}>
            {rotulo}
          </th>
        ))}
        <th scope="col" className={`${celula} font-medium`}>
          Custo
        </th>
        <th scope="col" className={`${celula} font-medium`}>
          Tempo médio
        </th>
      </tr>
    </thead>
  );
}
