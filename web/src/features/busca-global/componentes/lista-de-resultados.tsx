import type { ResultadoDaBusca } from "../api/busca";
import { agrupar, ROTULO_DO_TIPO } from "../rotulos";

interface Props {
  resultados: ResultadoDaBusca[];
  aoAbrir: (r: ResultadoDaBusca) => void;
}

// resultados agrupados por tipo; o achado da IA mostra o [n] e o porquê (ItemDoResultado.tsx do NM ONE)
export function ListaDeResultados({ resultados, aoAbrir }: Props) {
  return (
    <div className="flex flex-col gap-2">
      {agrupar(resultados).map(([tipo, lista]) => (
        <div key={tipo}>
          <p className="px-2 pb-1 text-xs font-medium text-muted-foreground">
            {ROTULO_DO_TIPO[tipo]}
          </p>
          {lista.map((r) => (
            <button
              key={`${r.tipo}-${r.id}`}
              type="button"
              onClick={() => aoAbrir(r)}
              className="flex w-full flex-col gap-0.5 rounded-md px-2 py-1.5 text-left hover:bg-pairar focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
            >
              <span className="flex items-center gap-2 text-sm">
                {r.numero !== undefined && (
                  <span className="text-xs text-muted-foreground tabular-nums">[{r.numero}]</span>
                )}
                <span className="truncate font-medium">{r.titulo || ROTULO_DO_TIPO[tipo]}</span>
              </span>
              <span className="line-clamp-2 text-xs text-muted-foreground">{r.trecho}</span>
              {r.porQueImporta && <span className="text-xs">{r.porQueImporta}</span>}
            </button>
          ))}
        </div>
      ))}
    </div>
  );
}
