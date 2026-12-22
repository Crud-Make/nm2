import type { Calculo, ResultadoCalculo } from "../../api/planilha";
import { mesBr, numeroDaApi } from "../../formatacao";
import { Fonte } from "./criterios-adotados";
import { TITULO_DE_SECAO } from "./visual";

type Indice = ResultadoCalculo["indices"][number];

// Índices utilizados (nome do Word e do PDF): fechado por padrão, a série inteira mês a mês
export function IndicesUtilizados({ resultado: r }: { resultado: ResultadoCalculo }) {
  if (r.indices.length === 0) return null;
  return (
    <details className="group min-w-0">
      <summary className="flex cursor-pointer list-none items-baseline gap-2 [&::-webkit-details-marker]:hidden">
        <span className={TITULO_DE_SECAO}>Índices utilizados</span>
        <span className="min-w-0 truncate text-[13px] text-muted-foreground">
          {r.indices.map((i) => i.nome).join(", ")}
        </span>
        <span className="ml-auto shrink-0 text-xs text-muted-foreground group-open:hidden">
          Ver série
        </span>
        <span className="ml-auto hidden shrink-0 text-xs text-muted-foreground group-open:inline">
          Fechar
        </span>
      </summary>
      <div className="mt-3 grid gap-6 @lg:grid-cols-2 @4xl:grid-cols-3">
        {r.indices.map((i) => (
          <SerieDoIndice key={i.serie} indice={i} />
        ))}
      </div>
    </details>
  );
}

function SerieDoIndice({ indice: i }: { indice: Indice }) {
  return (
    <div className="min-w-0">
      <p className="text-[13px] font-medium">
        {i.nome}
        {i.codigo !== undefined && (
          <span className="font-normal text-muted-foreground"> · SGS {i.codigo}</span>
        )}
      </p>
      <p className="text-xs text-muted-foreground">
        <Fonte texto={i.fonte} />
      </p>
      <div className="mt-2 max-h-60 overflow-auto rounded-md border">
        <table className="w-full text-xs tabular-nums">
          <tbody className="[&_td]:border-b [&_td]:border-border/50 [&_tr:nth-child(even)]:bg-(--res-zebra)">
            {i.valores.map((v) => (
              <tr key={v.mes}>
                <td className="px-3 py-1">{mesBr(v.mes)}</td>
                <td className="px-3 py-1 text-right">{numeroDaApi(v.valor)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function textoDoValor(v: unknown): string {
  if (v === undefined || v === null || v === "") return "vazio";
  if (typeof v === "string" || typeof v === "number" || typeof v === "boolean") return String(v);
  return JSON.stringify(v);
}

// Observações da pessoa e o que o Caco mudou no formulário por causa delas
export function Observacoes({ calculo: c }: { calculo: Calculo }) {
  const texto = c.observacoes?.trim() ?? "";
  if (texto === "" && c.ajustesDoCaco.length === 0) return null;
  return (
    <section className="space-y-2">
      <h3 className={TITULO_DE_SECAO}>Observações</h3>
      {texto !== "" && <p className="text-[13px] whitespace-pre-line text-texto-2">{texto}</p>}
      {c.ajustesDoCaco.length > 0 && (
        <ul className="space-y-1 text-[13px] text-texto-2">
          {c.ajustesDoCaco.map((a) => (
            <li key={`${a.campo}-${a.trecho}`}>
              <span className="font-medium">{a.campo}</span>: {textoDoValor(a.de)} →{" "}
              {textoDoValor(a.para)}
              <span className="text-muted-foreground"> (“{a.trecho}”)</span>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
