import type { ResultadoCalculo } from "../../api/planilha";
import { ehNumero, valorDoCalculo } from "../../formatacao";
import { LinhaDeStatus, avisosDoResultado, ehLinhaDeStatus } from "./status-do-resultado";
import { BLOCO_DA_COLUNA, TITULO_DE_SECAO } from "./visual";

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

// lado a lado com divisores; no cartão estreito, uma por linha com o valor à direita
const COLUNAS_DAS_PARCIAIS = ["", "@2xs:grid-cols-1", "@2xs:grid-cols-2", "@2xs:grid-cols-3"];

/*
 * O cartão da coluna "Resumo e prévia do PDF": avisos curtos, a situação, o total grande em Royal
 * Deep Blue e até três parciais lado a lado. Sem destaque (criminal), o primeiro item vira o grande.
 */
export function ResumoCompacto({ resultado: r }: { resultado: ResultadoCalculo }) {
  const status = r.resumo.filter(ehLinhaDeStatus);
  const resto = r.resumo.filter((x) => !ehLinhaDeStatus(x));
  const principal = resto.find((x) => x.destaque === true) ?? resto[0];
  const parciais = resto.filter((x) => x !== principal).slice(0, 3);
  return (
    <section
      aria-label="Resumo do cálculo"
      className={`${BLOCO_DA_COLUNA} @container space-y-3 px-4 py-3.5`}
    >
      <AvisosCurtos avisos={avisosDoResultado(r)} />
      {status.map((x) => (
        <LinhaDeStatus key={x.chave} item={x} />
      ))}
      {principal !== undefined && <Principal item={principal} />}
      {parciais.length > 0 && <Parciais itens={parciais} />}
    </section>
  );
}

function Principal({ item }: { item: Item }) {
  return (
    <div className="min-w-0">
      <p className="text-[11px] font-medium tracking-wide text-muted-foreground uppercase">
        {item.rotulo}
      </p>
      <p className="mt-0.5 truncate text-[28px] leading-tight font-semibold tracking-tight text-(--calc-total) tabular-nums">
        {valorDoCalculo(item.valor, item.tipo)}
      </p>
    </div>
  );
}

function Parciais({ itens }: { itens: Item[] }) {
  return (
    <dl
      className={`grid divide-y border-t pt-1 @2xs:divide-x @2xs:divide-y-0 @2xs:pt-3 ${COLUNAS_DAS_PARCIAIS[itens.length]}`}
    >
      {itens.map((x) => (
        <div
          key={x.chave}
          className="flex min-w-0 items-baseline justify-between gap-3 py-1.5 @2xs:block @2xs:px-3 @2xs:py-0 @2xs:first:pl-0 @2xs:last:pr-0"
        >
          <dt className="min-w-0 truncate text-[11px] text-muted-foreground" title={x.rotulo}>
            {x.rotulo}
          </dt>
          <dd className="shrink-0 text-[13px] font-semibold whitespace-nowrap tabular-nums @2xs:mt-0.5">
            {valorDoCalculo(x.valor, x.tipo)}
          </dd>
        </div>
      ))}
    </dl>
  );
}

// uma linha por aviso; o texto inteiro fica no título e na memória completa
function AvisosCurtos({ avisos }: { avisos: string[] }) {
  if (avisos.length === 0) return null;
  return (
    <ul
      aria-label="Avisos"
      className="space-y-0.5 border-l-[3px] border-atencao bg-atencao-fundo py-1.5 pr-2 pl-2.5"
    >
      {avisos.map((a) => (
        <li key={a} title={a} className="truncate text-xs text-foreground">
          {a}
        </li>
      ))}
    </ul>
  );
}
