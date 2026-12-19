import { EstadoVazio } from "@/ui/estado";

import type { Recebimento } from "../api/recebimentos";
import { LinhaDoRecebimento } from "./linha-do-recebimento";

export function TabelaDeRecebimentos({ itens }: { itens: Recebimento[] }) {
  if (itens.length === 0) {
    return (
      <EstadoVazio titulo="Nenhum recebimento encontrado">
        Ajuste os filtros ou cadastre um novo recebimento
      </EstadoVazio>
    );
  }
  return (
    <div className="overflow-x-auto border-t border-border">
      <table className="w-full text-sm">
        <thead>
          <tr className="border-b border-border text-left text-xs text-muted-foreground">
            <th className="px-3 py-2 font-normal">Cliente</th>
            <th className="px-3 py-2 font-normal">Processo / NB</th>
            <th className="px-3 py-2 font-normal">Tipo</th>
            <th className="px-3 py-2 text-right font-normal">Valor</th>
            <th className="px-3 py-2 font-normal">Prazo</th>
            <th className="px-3 py-2 font-normal">Responsável</th>
            <th className="px-3 py-2 print:hidden" />
          </tr>
        </thead>
        <tbody>
          {itens.map((recebimento) => (
            <LinhaDoRecebimento
              key={recebimento.id}
              recebimento={recebimento}
            />
          ))}
        </tbody>
      </table>
    </div>
  );
}
