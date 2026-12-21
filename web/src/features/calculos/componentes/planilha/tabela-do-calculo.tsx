import { cn } from "cn";

import type { TabelaDoCalculo } from "../../api/planilha";
import { ehNumero, valorDoCalculo } from "../../formatacao";

type Coluna = TabelaDoCalculo["colunas"][number];

function Celula({
  coluna,
  valor,
  primeira,
}: {
  coluna: Coluna;
  valor: string | null | undefined;
  primeira: boolean;
}) {
  return (
    <td
      className={cn(
        "px-2 py-1.5 whitespace-nowrap",
        ehNumero(coluna.tipo) && !primeira && "text-right",
      )}
    >
      {valorDoCalculo(valor, coluna.tipo)}
    </td>
  );
}

// tabela do motor como veio: números à direita, prescritas esmaecidas, totais no rodapé
export function TabelaDoCalculo({ tabela }: { tabela: TabelaDoCalculo }) {
  const { colunas, linhas, totais } = tabela;
  return (
    <section className="space-y-2">
      <h3 className="text-sm font-semibold">{tabela.titulo}</h3>
      {linhas.length === 0 ? (
        <p className="text-xs text-muted-foreground">Nenhuma linha nesta tabela.</p>
      ) : (
        <div className="max-h-96 overflow-auto rounded-lg border">
          <table className="w-full text-xs tabular-nums">
            <thead className="sticky top-0 bg-muted">
              <tr>
                {colunas.map((c, i) => (
                  <th
                    key={c.chave}
                    scope="col"
                    className={cn(
                      "px-2 py-1.5 font-medium whitespace-nowrap",
                      ehNumero(c.tipo) && i > 0 ? "text-right" : "text-left",
                    )}
                  >
                    {c.rotulo}
                  </th>
                ))}
                <th scope="col" className="px-2 py-1.5">
                  <span className="sr-only">Situação</span>
                </th>
              </tr>
            </thead>
            <Corpo tabela={tabela} />
            {totais !== undefined && <Totais colunas={colunas} totais={totais} />}
          </table>
        </div>
      )}
    </section>
  );
}

function Totais({ colunas, totais }: { colunas: Coluna[]; totais: Record<string, string | null> }) {
  return (
    <tfoot className="sticky bottom-0 border-t-2 bg-muted font-semibold">
      <tr>
        {colunas.map((c, i) => {
          const valor = totais[c.chave];
          if (i === 0 && (valor === undefined || valor === null)) {
            return (
              <td key={c.chave} className="px-2 py-1.5">
                Total
              </td>
            );
          }
          if (valor === undefined) return <td key={c.chave} />;
          return <Celula key={c.chave} coluna={c} valor={valor} primeira={i === 0} />;
        })}
        <td />
      </tr>
    </tfoot>
  );
}

function Corpo({ tabela: { colunas, linhas } }: { tabela: TabelaDoCalculo }) {
  return (
    <tbody className="divide-y">
      {linhas.map((l, n) => {
        const marca = l.marca ?? "normal";
        return (
          <tr
            key={n}
            data-marca={marca}
            className={cn(
              marca === "prescrita" && "text-muted-foreground opacity-60",
              (marca === "subtotal" || marca === "total") && "bg-muted/50 font-medium",
            )}
          >
            {colunas.map((c, i) => (
              <Celula key={c.chave} coluna={c} valor={l.valores[c.chave]} primeira={i === 0} />
            ))}
            <td className="px-2 py-1.5 text-[11px] whitespace-nowrap">
              {marca === "prescrita" ? "prescrita" : ""}
            </td>
          </tr>
        );
      })}
    </tbody>
  );
}
