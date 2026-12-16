import { cn } from "cn";

import { useEquipe, useTiposDeAudiencia } from "../api/audiencias";
import { STATUS, type StatusAudiencia, type TipoAudiencia } from "../rotulos";
import { Icone } from "./icones";

export interface Filtros {
  tipo?: TipoAudiencia;
  status?: StatusAudiencia;
  advogado?: string;
  proximas: boolean;
  pendencias: boolean;
  busca: string;
}

export type Vista = "agenda" | "lista" | "mes";

const ROTULO_DA_VISTA: Record<Vista, string> = { agenda: "Agenda", lista: "Lista", mes: "Mês" };

const SELETOR = "h-8 rounded-md border border-input bg-card px-2 text-xs";

function chip(ativo: boolean) {
  return cn(
    "flex h-8 shrink-0 items-center gap-1 rounded-md border px-2.5 text-xs transition-colors",
    ativo
      ? "border-primary bg-primary text-primary-foreground"
      : "border-border bg-card text-muted-foreground hover:bg-pairar",
  );
}

// "" é "todos"; o resto só passa se for uma das chaves das opções
function Seletor<K extends string>(p: {
  rotulo: string;
  todos: string;
  opcoes: Record<K, string>;
  valor?: K;
  aoMudar: (valor?: K) => void;
}) {
  const escolher = (valor: string) =>
    p.aoMudar(Object.keys(p.opcoes).find((k): k is K => k === valor));
  return (
    <select
      aria-label={p.rotulo}
      className={SELETOR}
      value={p.valor ?? ""}
      onChange={(e) => escolher(e.target.value)}
    >
      <option value="">{p.todos}</option>
      {Object.entries<string>(p.opcoes).map(([valor, rotulo]) => (
        <option key={valor} value={valor}>
          {rotulo}
        </option>
      ))}
    </select>
  );
}

function Busca({ valor, aoMudar }: { valor: string; aoMudar: (busca: string) => void }) {
  return (
    <label className="relative">
      <span className="absolute top-1/2 left-2.5 -translate-y-1/2 text-muted-foreground">
        <Icone nome="busca" className="h-3.5 w-3.5" />
      </span>
      <input
        name="busca"
        aria-label="Buscar cliente ou processo"
        placeholder="Cliente ou processo..."
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
        className={cn(SELETOR, "w-[190px] pl-8")}
      />
    </label>
  );
}

function Alternar(p: { rotulo: string; ativo: boolean; aoMudar: () => void }) {
  return (
    <button type="button" className={chip(p.ativo)} aria-pressed={p.ativo} onClick={p.aoMudar}>
      {p.rotulo}
    </button>
  );
}

function Vistas({ vista, aoMudar }: { vista: Vista; aoMudar: (vista: Vista) => void }) {
  return (
    <div role="tablist" className="flex h-8 items-center gap-1 rounded-md bg-muted p-1">
      {(["agenda", "lista", "mes"] as const).map((v) => (
        <button
          key={v}
          type="button"
          role="tab"
          aria-selected={vista === v}
          onClick={() => aoMudar(v)}
          className={cn(
            "h-6 rounded px-2.5 text-xs",
            vista === v ? "bg-card text-foreground shadow-sm" : "text-muted-foreground",
          )}
        >
          {ROTULO_DA_VISTA[v]}
        </button>
      ))}
    </div>
  );
}

interface Props {
  filtros: Filtros;
  aoMudar: (mudanca: Partial<Filtros>) => void;
  dia?: string;
  aoLimparDia: () => void;
  vista: Vista;
  aoMudarVista: (vista: Vista) => void;
}

function Seletores({ filtros, aoMudar }: Pick<Props, "filtros" | "aoMudar">) {
  const equipe = useEquipe();
  const advogados = Object.fromEntries((equipe.data ?? []).map((u) => [u.id, u.nome]));
  const tipos = Object.fromEntries(
    (useTiposDeAudiencia().data ?? []).map((t) => [t.chave, t.rotulo]),
  );
  return (
    <>
      <Seletor
        rotulo="Tipo"
        todos="Todos os tipos"
        opcoes={tipos}
        valor={filtros.tipo}
        aoMudar={(tipo) => aoMudar({ tipo })}
      />
      <Seletor
        rotulo="Status"
        todos="Todos status"
        opcoes={STATUS}
        valor={filtros.status}
        aoMudar={(status) => aoMudar({ status })}
      />
      <Seletor
        rotulo="Advogado"
        todos="Todos advogados"
        opcoes={advogados}
        valor={filtros.advogado}
        aoMudar={(advogado) => aoMudar({ advogado })}
      />
    </>
  );
}

export function FiltrosDasAudiencias({ filtros, aoMudar, ...p }: Props) {
  return (
    <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
      <div className="flex flex-wrap items-center gap-1.5">
        <Busca valor={filtros.busca} aoMudar={(busca) => aoMudar({ busca })} />
        <Seletores filtros={filtros} aoMudar={aoMudar} />
        <Alternar
          rotulo="Próximas"
          ativo={filtros.proximas}
          aoMudar={() => aoMudar({ proximas: !filtros.proximas })}
        />
        <Alternar
          rotulo="Com pendências"
          ativo={filtros.pendencias}
          aoMudar={() => aoMudar({ pendencias: !filtros.pendencias })}
        />
        {p.dia !== undefined && (
          <button type="button" className={chip(true)} onClick={p.aoLimparDia}>
            {p.dia.slice(8, 10)}/{p.dia.slice(5, 7)} ×
          </button>
        )}
      </div>
      <Vistas vista={p.vista} aoMudar={p.aoMudarVista} />
    </div>
  );
}
