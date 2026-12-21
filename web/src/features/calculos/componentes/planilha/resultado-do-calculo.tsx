import type { Calculo, ResultadoCalculo } from "../../api/planilha";
import { dataBr, ehNumero, mesBr, numeroDaApi, valorDoCalculo } from "../../formatacao";
import { AcoesDoCalculo } from "./acoes-do-calculo";
import { LinhaDeStatus, ehLinhaDeStatus } from "./status-do-resultado";
import { TabelaDoCalculo } from "./tabela-do-calculo";

type Props = { calculo: Calculo; aoRefazer: () => void };

// o resultado como o motor devolveu; é o mesmo que vai para o PDF, o Word e o Excel
export function ResultadoDoCalculo({ calculo, aoRefazer }: Props) {
  const r = calculo.resultado;
  return (
    <div className="min-w-0 space-y-5 rounded-lg border bg-card p-4">
      <div className="min-w-0">
        <h2 className="text-lg leading-tight font-semibold">{r.titulo}</h2>
        <p className="mt-1 text-xs text-muted-foreground tabular-nums">
          Conta em {dataBr(r.dataBase)} · regras de {dataBr(r.versaoRegras)} · feito em{" "}
          {new Date(calculo.criadoEm).toLocaleDateString("pt-BR", {
            timeZone: "America/Sao_Paulo",
          })}
        </p>
        {r.situacao === "em_conferencia" && !r.avisos.some((a) => /^em conferência/i.test(a)) && (
          <p className="mt-1 text-xs text-atencao">
            Em conferência: este tipo ainda não tem gabarito oficial. Confira antes de juntar.
          </p>
        )}
      </div>
      {r.avisos.length > 0 && (
        <ul aria-label="Avisos do cálculo" className="space-y-1 border-l-2 border-atencao pl-3">
          {r.avisos.map((a) => (
            <li key={a} className="text-xs text-atencao">
              {a}
            </li>
          ))}
        </ul>
      )}
      <Resumo resultado={r} />
      {r.tabelas.map((t) => (
        <TabelaDoCalculo key={t.chave} tabela={t} />
      ))}
      <Criterios resultado={r} />
      <Indices resultado={r} />
      <AcoesDoCalculo calculo={calculo} aoRefazer={aoRefazer} />
    </div>
  );
}

function Resumo({ resultado: r }: { resultado: ResultadoCalculo }) {
  const destaque = r.resumo.find((x) => x.destaque === true && !ehLinhaDeStatus(x));
  const status = r.resumo.filter(ehLinhaDeStatus);
  const demais = r.resumo.filter((x) => x !== destaque && !ehLinhaDeStatus(x));
  return (
    <div className="space-y-3">
      {status.map((x) => (
        <LinhaDeStatus key={x.chave} item={x} />
      ))}
      {destaque !== undefined && (
        <div className="border-l-2 border-canal-acento pl-3">
          <p className="text-xs text-muted-foreground">{destaque.rotulo}</p>
          <p className="mt-1 text-3xl font-semibold tabular-nums">
            {valorDoCalculo(destaque.valor, destaque.tipo)}
          </p>
        </div>
      )}
      {demais.length > 0 && (
        <dl className="grid grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-3">
          {demais.map((x) => (
            <div key={x.chave} className="min-w-0 border-b pb-1.5">
              <dt className="text-[11px] text-muted-foreground">{x.rotulo}</dt>
              <dd
                className={`text-sm font-medium tabular-nums ${ehNumero(x.tipo) ? "text-right" : ""}`}
              >
                {valorDoCalculo(x.valor, x.tipo)}
              </dd>
            </div>
          ))}
        </dl>
      )}
    </div>
  );
}

function Criterios({ resultado: r }: { resultado: ResultadoCalculo }) {
  if (r.criterios.length === 0) return null;
  return (
    <section className="space-y-2">
      <h3 className="text-sm font-semibold">Critérios adotados</h3>
      <ul className="divide-y rounded-lg border">
        {r.criterios.map((c) => (
          <li key={c.chave} className="px-3 py-2">
            <p className="text-sm">
              <span className="text-muted-foreground">{c.rotulo}: </span>
              {c.escolha}
              {!c.padrao && (
                <span className="ml-2 rounded-md bg-atencao-fundo px-1.5 py-0.5 text-[11px] text-atencao">
                  {c.porForcaDoTitulo === true ? "fixado pelo título" : "não é o padrão"}
                </span>
              )}
            </p>
            <p className="mt-0.5 text-[11px] text-muted-foreground">{c.fonte}</p>
          </li>
        ))}
      </ul>
      {r.fundamentos.length > 0 && (
        <ul className="list-disc space-y-0.5 pl-5 text-[11px] text-muted-foreground">
          {r.fundamentos.map((f) => (
            <li key={f}>{f}</li>
          ))}
        </ul>
      )}
    </section>
  );
}

function Indices({ resultado: r }: { resultado: ResultadoCalculo }) {
  if (r.indices.length === 0) return null;
  return (
    <details className="rounded-lg bg-muted/50 p-3">
      <summary className="cursor-pointer text-xs font-medium">
        Índices usados ({r.indices.map((i) => i.nome).join(", ")})
      </summary>
      <div className="mt-3 grid gap-4 sm:grid-cols-2">
        {r.indices.map((i) => (
          <div key={i.serie} className="min-w-0">
            <p className="text-xs font-medium">
              {i.nome}
              {i.codigo !== undefined && (
                <span className="font-normal text-muted-foreground"> · SGS {i.codigo}</span>
              )}
            </p>
            <p className="text-[11px] text-muted-foreground">{i.fonte}</p>
            <div className="mt-1 max-h-60 overflow-auto">
              <table className="mt-1 w-full text-[11px] tabular-nums">
                <tbody className="divide-y">
                  {i.valores.map((v) => (
                    <tr key={v.mes}>
                      <td className="py-0.5">{mesBr(v.mes)}</td>
                      <td className="py-0.5 text-right">{numeroDaApi(v.valor)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        ))}
      </div>
    </details>
  );
}
