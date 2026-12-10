import { cn } from "cn";

import { useEtiquetasEmUso } from "../../api/filtros";
import type { FiltrosDaCaixa } from "../../busca";
import { MAXIMO_DE_ETIQUETAS } from "../../regras/etiquetas";
import { usePopover } from "../caixa-de-mensagem/use-popover";

interface Props {
  filtros: FiltrosDaCaixa;
  aoMudar: (mudanca: Partial<FiltrosDaCaixa>) => void;
}

const ID_DO_PAINEL = "filtro-de-etiquetas";

export function FiltroDeEtiquetas({
  filtros,
  aoMudar,
  classe,
}: Props & { classe: string }) {
  const { aberto, area, alternar } = usePopover();
  const total = filtros.etiquetas?.length ?? 0;
  return (
    <div ref={area} className="relative">
      <button
        type="button"
        aria-expanded={aberto}
        aria-controls={aberto ? ID_DO_PAINEL : undefined}
        className={classe}
        onClick={alternar}
      >
        Etiquetas
        {total > 0 && <span className="tabular-nums"> · {total}</span>}
      </button>
      {aberto && <PainelDeEtiquetas filtros={filtros} aoMudar={aoMudar} />}
    </div>
  );
}

// a escolhida que já não está em uso continua na lista para poder desmarcar
function opcoes(
  emUso: readonly string[],
  escolhidas: readonly string[],
): string[] {
  const todas = [...emUso, ...escolhidas.filter((e) => !emUso.includes(e))];
  return todas.toSorted((a, b) => a.localeCompare(b, "pt-BR"));
}

function alternarEtiqueta(
  filtros: FiltrosDaCaixa,
  etiqueta: string,
): Partial<FiltrosDaCaixa> {
  const atuais = filtros.etiquetas ?? [];
  const novas = atuais.includes(etiqueta)
    ? atuais.filter((e) => e !== etiqueta)
    : [...atuais, etiqueta].slice(0, MAXIMO_DE_ETIQUETAS);
  return {
    etiquetas: novas.length > 0 ? novas : undefined,
    modoEtiquetas: novas.length > 1 ? filtros.modoEtiquetas : undefined,
    conversa: undefined,
  };
}

function PainelDeEtiquetas({ filtros, aoMudar }: Props) {
  const emUso = useEtiquetasEmUso();
  const escolhidas = filtros.etiquetas ?? [];
  return (
    <div
      id={ID_DO_PAINEL}
      role="group"
      aria-label="Filtrar por etiquetas"
      className="absolute top-full left-0 z-20 mt-2 w-64 rounded-xl border bg-card p-1.5 shadow-flutuante"
    >
      {escolhidas.length > 1 && (
        <ModoDasEtiquetas filtros={filtros} aoMudar={aoMudar} />
      )}
      <ConteudoDoPainel
        consulta={emUso}
        escolhidas={escolhidas}
        aoAlternar={(etiqueta) => aoMudar(alternarEtiqueta(filtros, etiqueta))}
      />
    </div>
  );
}

interface ConteudoProps {
  consulta: ReturnType<typeof useEtiquetasEmUso>;
  escolhidas: readonly string[];
  aoAlternar: (etiqueta: string) => void;
}

function ConteudoDoPainel({ consulta, escolhidas, aoAlternar }: ConteudoProps) {
  if (consulta.isPending)
    return <p className="px-2.5 py-2 text-[13px]">Carregando etiquetas…</p>;
  if (consulta.isError) {
    return (
      <p role="alert" className="px-2.5 py-2 text-[13px] text-destructive">
        Não foi possível carregar as etiquetas.{" "}
        <button
          type="button"
          className="underline"
          onClick={() => void consulta.refetch()}
        >
          Tentar de novo
        </button>
      </p>
    );
  }
  const lista = opcoes(consulta.data, escolhidas);
  if (lista.length === 0) {
    return (
      <p className="px-2.5 py-2 text-[13px] text-muted-foreground">
        Nenhuma etiqueta ainda
      </p>
    );
  }
  return (
    <ul className="max-h-64 overflow-y-auto">
      {lista.map((etiqueta) => (
        <li key={etiqueta}>
          <label className="flex cursor-pointer items-center gap-2.5 rounded-lg px-2.5 py-2 text-[13px] hover:bg-pairar">
            <input
              type="checkbox"
              className="size-4 accent-canal-acento"
              checked={escolhidas.includes(etiqueta)}
              onChange={() => aoAlternar(etiqueta)}
            />
            <span className="truncate">{etiqueta}</span>
          </label>
        </li>
      ))}
    </ul>
  );
}

const modos = [
  { valor: undefined, rotulo: "Todas (E)" },
  { valor: "ou", rotulo: "Qualquer uma (OU)" },
] as const;

// E é o padrão: a conversa tem todas as escolhidas; OU: pelo menos uma (spec 012, item 11)
function ModoDasEtiquetas({ filtros, aoMudar }: Props) {
  return (
    <div
      role="group"
      aria-label="Combinar etiquetas"
      className="flex gap-1 border-b p-1 pb-2"
    >
      {modos.map(({ valor, rotulo }) => (
        <button
          key={rotulo}
          type="button"
          aria-pressed={filtros.modoEtiquetas === valor}
          onClick={() => aoMudar({ modoEtiquetas: valor, conversa: undefined })}
          className={cn(
            "h-7 flex-1 rounded-md text-xs focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none",
            filtros.modoEtiquetas === valor
              ? "bg-canal-acento-suave font-semibold text-canal-acento-texto"
              : "font-medium text-muted-foreground hover:bg-pairar hover:text-foreground",
          )}
        >
          {rotulo}
        </button>
      ))}
    </div>
  );
}
