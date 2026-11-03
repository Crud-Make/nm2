import type { Consulta } from "../api/candidatos";
import { STATUS, statusDe, type StatusCandidato } from "../rotulos";

export interface Filtros {
  status?: StatusCandidato;
  busca: string;
  pagina: number;
}

export function consultaDe(filtros: Filtros): Consulta {
  const busca = filtros.busca.trim();
  return {
    status: filtros.status,
    busca: busca === "" ? undefined : busca,
    pagina: filtros.pagina,
  };
}

export function temFiltro(filtros: Filtros): boolean {
  return filtros.status !== undefined || filtros.busca.trim() !== "";
}

export function FiltrosDaLista(p: {
  filtros: Filtros;
  aoMudar: (parcial: Partial<Filtros>) => void;
}) {
  return (
    <div className="flex flex-wrap items-center gap-3">
      <input
        aria-label="Buscar candidato"
        placeholder="Buscar candidato..."
        value={p.filtros.busca}
        onChange={(evento) => p.aoMudar({ busca: evento.target.value })}
        className="h-10 w-full max-w-sm rounded-lg border border-input bg-card px-3 text-sm"
      />
      <select
        aria-label="Status"
        value={p.filtros.status ?? ""}
        onChange={(evento) => p.aoMudar({ status: statusDe(evento.target.value) })}
        className="h-10 w-44 rounded-lg border border-input bg-card px-3 text-sm"
      >
        <option value="">Todos</option>
        {Object.entries(STATUS).map(([valor, rotulo]) => (
          <option key={valor} value={valor}>
            {rotulo}
          </option>
        ))}
      </select>
    </div>
  );
}
