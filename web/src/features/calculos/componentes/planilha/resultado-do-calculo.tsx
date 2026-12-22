import "../calculos.css";
import "./resultado.css";

import { cn } from "cn";

import type { Calculo, ResultadoCalculo } from "../../api/planilha";
import { AcoesDoCalculo, AnexoDoCalculo } from "./acoes-do-calculo";
import { IndicesUtilizados, Observacoes } from "./complementos-do-resultado";
import { CriteriosAdotados } from "./criterios-adotados";
import { useIdentificacao } from "./identificacao";
import { ResumoDoCalculo } from "./resumo-do-calculo";
import { TabelaDoCalculo } from "./tabela-do-calculo";

type Props = { calculo: Calculo; aoRefazer: () => void };

/*
 * O resultado como o motor devolveu; é o mesmo que vai para o PDF, o Word e o Excel, na mesma ordem
 * de blocos e com os mesmos nomes (design.md §3 e §4). Única diferença: na tela os avisos vêm logo
 * depois da identificação, para serem lidos antes do total; no documento ficam no fim.
 */
export function ResultadoDoCalculo({ calculo, aoRefazer }: Props) {
  const r = calculo.resultado;
  return (
    <article className="calculos @container min-w-0 rounded-lg border bg-card">
      <Faixa calculo={calculo} aoRefazer={aoRefazer} />
      <div className="min-w-0 space-y-7 px-4 py-5 sm:px-5">
        <Avisos resultado={r} />
        <ResumoDoCalculo resultado={r} />
        {r.tabelas.map((t) => (
          <TabelaDoCalculo key={t.chave} tabela={t} />
        ))}
        <CriteriosAdotados resultado={r} />
        <IndicesUtilizados resultado={r} />
        <Observacoes calculo={calculo} />
      </div>
      <footer className="border-t px-4 py-3 sm:px-5">
        <AnexoDoCalculo calculo={calculo} />
      </footer>
    </article>
  );
}

// faixa do topo: o que é, de quem, quando, e os arquivos à direita
function Faixa({ calculo, aoRefazer }: Props) {
  const itens = useIdentificacao(calculo);
  return (
    <header className="flex flex-col gap-4 border-b px-4 py-4 sm:px-5 @3xl:flex-row @3xl:items-start @3xl:justify-between">
      <div className="min-w-0 space-y-3">
        <div>
          <p className="text-xs text-muted-foreground">Memória de cálculo</p>
          <h2 className="mt-0.5 text-xl leading-tight font-semibold text-(--calc-titulo)">
            {calculo.resultado.titulo}
          </h2>
        </div>
        <dl className="flex flex-wrap gap-x-8 gap-y-2">
          {itens.map((i) => (
            <div key={i.rotulo} className="max-w-[20rem] min-w-[7.5rem]">
              <dt className="text-[11px] text-muted-foreground">{i.rotulo}</dt>
              <dd
                className={cn(
                  "text-[13px] font-medium [overflow-wrap:anywhere] tabular-nums",
                  i.rotulo === "Processo" && "whitespace-nowrap",
                )}
              >
                {i.valor}
              </dd>
            </div>
          ))}
        </dl>
      </div>
      <div className="shrink-0">
        <AcoesDoCalculo calculo={calculo} aoRefazer={aoRefazer} />
      </div>
    </header>
  );
}

const EM_CONFERENCIA =
  "Em conferência: este tipo ainda não tem gabarito oficial. Confira antes de juntar.";

// avisos uma vez só, num bloco âmbar com texto; o "em conferência" não repete se o motor já disse
function Avisos({ resultado: r }: { resultado: ResultadoCalculo }) {
  const conferencia =
    r.situacao === "em_conferencia" && !r.avisos.some((a) => /^em conferência/i.test(a));
  const avisos = conferencia ? [EM_CONFERENCIA, ...r.avisos] : r.avisos;
  if (avisos.length === 0) return null;
  return (
    <div className="rounded-md border-l-[3px] border-atencao bg-atencao-fundo px-4 py-3">
      <p className="text-[13px] font-semibold text-atencao">
        {avisos.length === 1 ? "Aviso" : "Avisos"}
      </p>
      <ul aria-label="Avisos do cálculo" className="mt-1 space-y-1">
        {avisos.map((a) => (
          <li key={a} className="text-[13px] text-foreground">
            {a}
          </li>
        ))}
      </ul>
    </div>
  );
}
