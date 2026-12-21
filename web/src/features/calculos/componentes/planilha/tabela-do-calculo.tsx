import { cn } from "cn";

import type { TabelaDoCalculo } from "../../api/planilha";
import { ehNumero, valorDoCalculo } from "../../formatacao";

type Coluna = TabelaDoCalculo["colunas"][number];

// a primeira coluna (competência, verba) fica parada quando a tabela rola para o lado
const FIXA = "sticky left-0 z-[1] border-r border-border/60";

type PropsDaCelula = {
  coluna: Coluna;
  valor: string | null | undefined;
  primeira: boolean;
  fundo?: string;
};

function Celula({ coluna, valor, primeira, fundo = "bg-card" }: PropsDaCelula) {
  return (
    <td
      className={cn(
        "px-2 py-1.5 whitespace-nowrap",
        ehNumero(coluna.tipo) && !primeira && "text-right",
        primeira && [FIXA, fundo],
      )}
    >
      {valorDoCalculo(valor, coluna.tipo)}
    </td>
  );
}

// tabela do motor como veio: números à direita, prescritas esmaecidas, totais no rodapé;
// tabela larga (a Mensal do trabalhista) rola dentro do próprio bloco, com cabeçalho e 1ª coluna parados
export function TabelaDoCalculo({ tabela }: { tabela: TabelaDoCalculo }) {
  const { colunas, linhas, totais } = tabela;
  return (
    <section className="min-w-0 space-y-2">
      <h3 className="text-sm font-semibold">{tabela.titulo}</h3>
      {linhas.length === 0 ? (
        <p className="text-xs text-muted-foreground">Nenhuma linha nesta tabela.</p>
      ) : (
        <div className="max-h-96 overflow-auto rounded-lg border">
          <table className="w-full border-separate border-spacing-0 text-xs tabular-nums">
            <thead className="sticky top-0 z-[2] bg-muted">
              <tr>
                {colunas.map((c, i) => (
                  <th
                    key={c.chave}
                    scope="col"
                    className={cn(
                      "border-b px-2 py-1.5 font-medium whitespace-nowrap",
                      ehNumero(c.tipo) && i > 0 ? "text-right" : "text-left",
                      i === 0 && [FIXA, "bg-muted"],
                    )}
                  >
                    {c.rotulo}
                  </th>
                ))}
                <th scope="col" className="border-b px-2 py-1.5">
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
    <tfoot className="sticky bottom-0 z-[2] bg-muted font-semibold [&_td]:border-t-2">
      <tr>
        {colunas.map((c, i) => {
          const valor = totais[c.chave];
          if (i === 0 && (valor === undefined || valor === null)) {
            return (
              <td key={c.chave} className={cn("border-t-2 px-2 py-1.5", FIXA, "bg-muted")}>
                Total
              </td>
            );
          }
          if (valor === undefined) return <td key={c.chave} className="border-t-2" />;
          return (
            <Celula key={c.chave} coluna={c} valor={valor} primeira={i === 0} fundo="bg-muted" />
          );
        })}
        <td />
      </tr>
    </tfoot>
  );
}

function Corpo({ tabela: { colunas, linhas } }: { tabela: TabelaDoCalculo }) {
  return (
    <tbody className="[&_td]:border-b [&_td]:border-border/60 [&_tr:last-child_td]:border-b-0">
      {linhas.map((l, n) => {
        const marca = l.marca ?? "normal";
        const destaque = marca === "subtotal" || marca === "total";
        return (
          <tr
            key={n}
            data-marca={marca}
            className={cn(
              marca === "prescrita" && "text-muted-foreground",
              destaque && "bg-muted font-medium",
            )}
          >
            {colunas.map((c, i) => (
              <Celula
                key={c.chave}
                coluna={c}
                valor={l.valores[c.chave]}
                primeira={i === 0}
                fundo={destaque ? "bg-muted" : "bg-card"}
              />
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
