import { cn } from "cn";

import type { TabelaDoCalculo } from "../../api/planilha";
import { ehNumero, valorDoCalculo } from "../../formatacao";
import { TITULO_DE_SECAO } from "./visual";

type Coluna = TabelaDoCalculo["colunas"][number];
type Linha = TabelaDoCalculo["linhas"][number];

// a primeira coluna (competência, verba) fica parada quando a tabela rola para o lado
const FIXA = "sticky left-0 z-[1] border-r border-border/60";

// fundos opacos (resultado.css): a 1ª coluna parada cobre o que passa por baixo dela
const FUNDO = {
  normal: "bg-card",
  zebra: "bg-(--res-zebra)",
  total: "bg-(--res-total)",
  cabeca: "bg-(--res-cabeca)",
} as const;
type Fundo = keyof typeof FUNDO;

type PropsDaCelula = {
  coluna: Coluna;
  valor: string | null | undefined;
  primeira: boolean;
};

function Celula({ coluna, valor, primeira }: PropsDaCelula) {
  return (
    <td
      className={cn(
        "px-3 py-1.5 whitespace-nowrap",
        ehNumero(coluna.tipo) && !primeira && "text-right",
        primeira && [FIXA, "bg-inherit"],
      )}
    >
      {valorDoCalculo(valor, coluna.tipo)}
    </td>
  );
}

// tabela do motor como veio: números à direita, prescritas em cinza, totais no rodapé;
// tabela larga (a Mensal do trabalhista) rola dentro do próprio bloco, com cabeçalho e 1ª coluna parados
export function TabelaDoCalculo({ tabela }: { tabela: TabelaDoCalculo }) {
  const { colunas, linhas, totais } = tabela;
  return (
    <section className="min-w-0 space-y-2">
      <h3 className={TITULO_DE_SECAO}>{tabela.titulo}</h3>
      {linhas.length === 0 ? (
        <p className="text-[13px] text-muted-foreground">Nenhuma linha nesta tabela.</p>
      ) : (
        <div
          className={cn(
            "max-h-[28rem] overflow-auto rounded-md border",
            colunas.length <= 3 && "w-fit max-w-full",
          )}
        >
          <table className="w-full border-separate border-spacing-0 text-[13px] tabular-nums">
            <Cabeca colunas={colunas} />
            <Corpo colunas={colunas} linhas={linhas} />
            {totais !== undefined && <Totais colunas={colunas} totais={totais} />}
          </table>
        </div>
      )}
    </section>
  );
}

function Cabeca({ colunas }: { colunas: Coluna[] }) {
  return (
    <thead className={cn("sticky top-0 z-[2]", FUNDO.cabeca)}>
      <tr>
        {colunas.map((c, i) => (
          <th
            key={c.chave}
            scope="col"
            className={cn(
              "border-b px-3 py-2 text-[12px] font-medium whitespace-nowrap text-texto-2",
              ehNumero(c.tipo) && i > 0 ? "text-right" : "text-left",
              i === 0 && [FIXA, FUNDO.cabeca],
            )}
          >
            {c.rotulo}
          </th>
        ))}
        <th scope="col" className="border-b px-3 py-2">
          <span className="sr-only">Situação</span>
        </th>
      </tr>
    </thead>
  );
}

function Totais({ colunas, totais }: { colunas: Coluna[]; totais: Record<string, string | null> }) {
  return (
    <tfoot className="sticky bottom-0 z-[2] font-semibold">
      <tr className={cn("[&>td]:border-t [&>td]:border-(--calc-titulo)/30", FUNDO.total)}>
        {colunas.map((c, i) => {
          const valor = totais[c.chave];
          if (i === 0 && (valor === undefined || valor === null)) {
            return (
              <td key={c.chave} className={cn("px-3 py-2", FIXA, FUNDO.total)}>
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

function fundoDa(marca: Linha["marca"], n: number): Fundo {
  if (marca === "subtotal" || marca === "total") return "total";
  return n % 2 === 1 ? "zebra" : "normal";
}

function Corpo({ colunas, linhas }: { colunas: Coluna[]; linhas: Linha[] }) {
  return (
    <tbody className="[&_td]:border-b [&_td]:border-border/50 [&_tr:last-child_td]:border-b-0">
      {linhas.map((l, n) => {
        const marca = l.marca ?? "normal";
        return (
          <tr
            key={n}
            data-marca={marca}
            className={cn(
              FUNDO[fundoDa(marca, n)],
              marca === "prescrita" && "text-muted-foreground italic",
              (marca === "subtotal" || marca === "total") && "font-semibold",
            )}
          >
            {colunas.map((c, i) => (
              <Celula key={c.chave} coluna={c} valor={l.valores[c.chave]} primeira={i === 0} />
            ))}
            <td className="px-3 py-1.5 text-[11px] whitespace-nowrap">
              {marca === "prescrita" ? "prescrita" : ""}
            </td>
          </tr>
        );
      })}
    </tbody>
  );
}
