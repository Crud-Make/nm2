import { cn } from "cn";

import { POR_PAGINA } from "../api/clientes";
import { Icone } from "./icones";

const BOTAO =
  "grid size-7 place-items-center rounded-md border text-xs tabular-nums hover:bg-pairar disabled:pointer-events-none disabled:opacity-50";

// 1, a vizinhança da atual e a última; o resto vira reticências (NM ONE ControladoriaPage.tsx:560-575)
export function paginasVisiveis(atual: number, total: number): number[] {
  const paginas: number[] = [];
  for (let p = 1; p <= total; p++) {
    if (p !== 1 && p !== total && Math.abs(p - atual) > 1) continue;
    if (paginas.length > 0 && p - (paginas.at(-1) ?? p) > 1) paginas.push(-1);
    paginas.push(p);
  }
  return paginas;
}

interface Props {
  pagina: number;
  total: number;
  aoIr: (pagina: number) => void;
}

export function Paginacao({ pagina, total, aoIr }: Props) {
  const totalDePaginas = Math.max(1, Math.ceil(total / POR_PAGINA));
  const primeiro = (pagina - 1) * POR_PAGINA + 1;
  const ultimo = Math.min(pagina * POR_PAGINA, total);
  return (
    <div className="flex flex-wrap items-center justify-between gap-3 px-1 text-xs text-muted-foreground">
      <span className="tabular-nums">
        {primeiro}–{ultimo} de {total} {total === 1 ? "cliente" : "clientes"}
      </span>
      {totalDePaginas > 1 && (
        <Botoes pagina={pagina} total={totalDePaginas} aoIr={aoIr} />
      )}
    </div>
  );
}

function Botoes({ pagina, total, aoIr }: Props) {
  return (
    <nav aria-label="Páginas" className="flex items-center gap-1">
      <Seta
        rotulo="Página anterior"
        icone="anterior"
        desligada={pagina === 1}
        aoIr={() => aoIr(pagina - 1)}
      />
      {paginasVisiveis(pagina, total).map((p, i) =>
        p === -1 ? (
          <span key={`reticencias-${i}`} className="px-1">
            …
          </span>
        ) : (
          <button
            key={p}
            type="button"
            aria-current={p === pagina ? "page" : undefined}
            className={cn(
              BOTAO,
              p === pagina &&
                "border-primary bg-primary text-primary-foreground",
            )}
            onClick={() => aoIr(p)}
          >
            {p}
          </button>
        ),
      )}
      <Seta
        rotulo="Próxima página"
        icone="proxima"
        desligada={pagina === total}
        aoIr={() => aoIr(pagina + 1)}
      />
    </nav>
  );
}

interface PropsDaSeta {
  rotulo: string;
  icone: "anterior" | "proxima";
  desligada: boolean;
  aoIr: () => void;
}

function Seta({ rotulo, icone, desligada, aoIr }: PropsDaSeta) {
  return (
    <button
      type="button"
      aria-label={rotulo}
      className={BOTAO}
      disabled={desligada}
      onClick={aoIr}
    >
      <Icone nome={icone} />
    </button>
  );
}
