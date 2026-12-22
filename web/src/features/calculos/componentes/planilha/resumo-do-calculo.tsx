import type { ResultadoCalculo } from "../../api/planilha";
import { ehNumero, valorDoCalculo } from "../../formatacao";
import { LinhaDeStatus, ehLinhaDeStatus } from "./status-do-resultado";
import { TITULO_DE_SECAO } from "./visual";

type Item = ResultadoCalculo["resumo"][number];

// Quadro-resumo (mesmo nome do Word e do PDF): situação, o total grande e o resto em rótulo e valor
export function ResumoDoCalculo({ resultado: r }: { resultado: ResultadoCalculo }) {
  const destaque = r.resumo.find((x) => x.destaque === true && !ehLinhaDeStatus(x));
  const status = r.resumo.filter(ehLinhaDeStatus);
  const demais = r.resumo.filter((x) => x !== destaque && !ehLinhaDeStatus(x));
  return (
    <section className="space-y-3">
      <h3 className={TITULO_DE_SECAO}>Quadro-resumo</h3>
      {status.map((x) => (
        <LinhaDeStatus key={x.chave} item={x} />
      ))}
      <div className="grid gap-x-8 gap-y-4 @3xl:grid-cols-[minmax(16rem,1fr)_minmax(0,2fr)]">
        {destaque !== undefined && <Destaque item={destaque} />}
        {demais.length > 0 && <Grade itens={demais} />}
      </div>
    </section>
  );
}

function Destaque({ item }: { item: Item }) {
  return (
    <div className="min-w-[16rem] self-start justify-self-start rounded-md bg-(--calc-gelo) py-3 pr-10 pl-4 @3xl:justify-self-stretch @3xl:pr-4">
      <p className="text-[13px] font-medium text-texto-2">{item.rotulo}</p>
      <p className="mt-1 text-[32px] leading-tight font-semibold tracking-tight text-(--calc-total) tabular-nums">
        {valorDoCalculo(item.valor, item.tipo)}
      </p>
    </div>
  );
}

function Grade({ itens }: { itens: Item[] }) {
  return (
    <dl className="grid content-start gap-x-8 @lg:grid-cols-2">
      {itens.map((x) => (
        <div
          key={x.chave}
          className="flex min-w-0 items-baseline justify-between gap-4 border-b border-border/70 py-1.5"
        >
          <dt className="min-w-0 text-[13px] text-muted-foreground">{x.rotulo}</dt>
          <dd
            className={`text-[13px] font-medium tabular-nums ${ehNumero(x.tipo) ? "shrink-0 text-right" : "text-right"}`}
          >
            {valorDoCalculo(x.valor, x.tipo)}
          </dd>
        </div>
      ))}
    </dl>
  );
}
