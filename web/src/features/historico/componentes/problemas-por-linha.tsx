import type { Relatorio } from "../api/tipos";
import { numero } from "../formatacao";

// só linha, campo e motivo: o valor do campo nunca aparece (spec 094, cenário 10)
export function ProblemasPorLinha({ problemas }: { problemas: Relatorio["problemas"] }) {
  if (problemas.length === 0) return null;
  return (
    <div className="space-y-1">
      <h4 className="text-sm font-semibold">Problemas por linha</h4>
      <table className="w-full max-w-2xl text-sm" aria-label="Problemas por linha">
        <thead className="text-left text-xs text-muted-foreground">
          <tr className="border-b">
            <th className="py-1 pr-3 text-right font-medium">Linha</th>
            <th className="py-1 pr-3 font-medium">Campo</th>
            <th className="py-1 font-medium">Motivo</th>
          </tr>
        </thead>
        <tbody className="divide-y">
          {problemas.map((p, i) => (
            <tr key={`${p.linha}-${p.campo ?? ""}-${i}`}>
              <td className="py-1 pr-3 text-right tabular-nums">{numero(p.linha)}</td>
              <td className="py-1 pr-3 font-mono text-xs">{p.campo ?? "—"}</td>
              <td className="py-1">{p.motivo}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {problemas.length === 200 && (
        <p className="text-xs text-muted-foreground">Mostrando os 200 primeiros problemas.</p>
      )}
    </div>
  );
}
