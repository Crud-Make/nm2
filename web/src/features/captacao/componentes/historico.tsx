import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useChegadas } from "../api/fontes";
import { dataEHora } from "../formatacao";

const RESULTADOS = { criado: "Criado", repetido: "Repetido", recusado: "Recusado" } as const;

export function Historico({ id }: { id: string }) {
  const consulta = useChegadas(id);
  return (
    <section aria-label="Histórico" className="space-y-2">
      <h3 className="text-sm font-semibold">Histórico</h3>
      {consulta.isPending ? (
        <Carregando rotulo="Lendo o histórico">
          <Esqueleto className="h-24 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler o histórico desta fonte."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.length === 0 ? (
        <EstadoVazio titulo="Nenhum lead recebido por esta fonte ainda" />
      ) : (
        <ul className="divide-y border-y text-sm">
          {consulta.data.map((c) => (
            <li key={c.id} className="grid gap-x-4 py-2 md:grid-cols-[10rem_6rem_1fr]">
              <span className="text-muted-foreground tabular-nums">{dataEHora(c.recebidaEm)}</span>
              <span className={c.resultado === "recusado" ? "text-destructive" : undefined}>
                {RESULTADOS[c.resultado]}
              </span>
              <span className="text-muted-foreground">{c.motivo ?? c.contato?.nome ?? ""}</span>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
