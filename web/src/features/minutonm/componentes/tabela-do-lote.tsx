import type { ReactNode } from "react";

interface Props {
  legenda: string;
  // cabeçalho da primeira coluna (Cliente ou Linha)
  primeira: ReactNode;
  colunas: string[];
  children: ReactNode;
}

// a tabela do lote: primeira coluna, uma por pergunta ou campo, situação e ações
export function TabelaDoLote({ legenda, primeira, colunas, children }: Props) {
  return (
    <div className="overflow-x-auto border-y border-border">
      <table className="w-full text-left text-sm">
        <caption className="sr-only">{legenda}</caption>
        <thead>
          <tr className="border-b border-border text-texto-2">
            {primeira}
            {colunas.map((c) => (
              <th key={c} scope="col" className="px-2 py-2 font-medium">
                {c}
              </th>
            ))}
            <th scope="col" className="px-2 py-2 font-medium">
              Situação
            </th>
            <th scope="col" className="px-2 py-2">
              <span className="sr-only">Ações</span>
            </th>
          </tr>
        </thead>
        <tbody className="divide-y divide-border">{children}</tbody>
      </table>
    </div>
  );
}
