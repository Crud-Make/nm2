import type { Previa } from "../../api/importacoes";
import { contar, rotuloDoItem } from "./textos";

type Item = Previa["itens"][number];

const COLUNAS = ["semMudanca", "bloqueados", "pendentes"] as const;
const numero = (n: number) => n.toLocaleString("pt-BR");
// "1.240 novos" e "38 a atualizar", só o que não é zero
function partes(i: Item): string[] {
  return [
    ...(i.novos > 0 ? [contar(i.novos, "novo", "novos")] : []),
    ...(i.aAtualizar > 0 ? [`${numero(i.aAtualizar)} a atualizar`] : []),
  ];
}

export function TabelaDaPrevia({ itens }: { itens: Item[] }) {
  if (itens.length === 0) {
    return (
      <p className="text-[13px] text-muted-foreground">
        O ClickUp não trouxe nada nos espaços escolhidos.
      </p>
    );
  }
  return (
    <table className="w-full text-[13px]">
      <thead>
        <tr className="border-b text-xs text-muted-foreground [&>th]:py-1 [&>th]:font-normal [&>th]:not-first:pl-1 [&>th]:not-first:text-right sm:[&>th]:not-first:pl-2">
          <th scope="col" className="text-left">
            Tipo
          </th>
          <th scope="col">Importáveis</th>
          <th scope="col">Sem mudança</th>
          <th scope="col">Bloqueados</th>
          <th scope="col">Pendentes</th>
        </tr>
      </thead>
      <tbody>
        {itens.map((i) => (
          <Linha key={i.tipo} item={i} />
        ))}
      </tbody>
    </table>
  );
}

function Linha({ item: i }: { item: Item }) {
  const importaveis = i.novos + i.aAtualizar;
  return (
    <tr className="border-b align-top last:border-b-0 [&>td]:py-1.5 [&>td]:pl-1 [&>td]:text-right [&>td]:tabular-nums sm:[&>td]:pl-2">
      <th scope="row" className="py-1.5 text-left font-normal text-texto-2">
        {rotuloDoItem(i.tipo)}
      </th>
      <td>
        <span className={importaveis === 0 ? "text-muted-foreground" : "font-semibold"}>
          {numero(importaveis)}
        </span>
        {importaveis > 0 && (
          <span className="block text-xs text-muted-foreground">
            {partes(i).map((p, n) => (
              <span key={p} className="whitespace-nowrap max-sm:block">
                {n > 0 && <span className="max-sm:hidden">, </span>}
                {p}
              </span>
            ))}
          </span>
        )}
      </td>
      {COLUNAS.map((c) => (
        <td key={c} className={i[c] === 0 ? "text-muted-foreground" : undefined}>
          {numero(i[c])}
        </td>
      ))}
    </tr>
  );
}
