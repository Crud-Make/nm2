import { useState, type ReactNode } from "react";

import type { components } from "@/api/esquema";
import { Input } from "@/ui/input";

import { diaEHora, diaEmSaoPaulo } from "../formatacao";
import { VAZIO } from "./quadro";
import { useSlots } from "./slots";

type Tarefa = components["schemas"]["TarefaDoPainelJuridico"];
export type FiltroDaLista =
  | "todas"
  | "hoje"
  | "amanha"
  | "semana"
  | "pendentes"
  | "concluidas"
  | "prazo_fatal";

const FILTROS: [FiltroDaLista, string][] = [
  ["todas", "Todas"],
  ["hoje", "Hoje"],
  ["amanha", "Amanhã"],
  ["semana", "Esta semana"],
  ["pendentes", "Pendentes"],
  ["concluidas", "Concluídas"],
  ["prazo_fatal", "Prazo fatal"],
];

const PRIORIDADE: Record<string, string> = {
  urgente: "bg-destructive/10 text-destructive",
  alta: "bg-amber-500/10 text-amber-700 dark:text-amber-400",
};

function Detalhe({ tarefa }: { tarefa: Tarefa }) {
  const partes = [tarefa.responsavel?.nome, tarefa.numeroProcesso, tarefa.cliente?.nome].filter(
    (x): x is string => x !== undefined && x !== "",
  );
  if (partes.length === 0) return null;
  return <span className="block truncate text-xs text-muted-foreground">{partes.join(" · ")}</span>;
}

function LinhaDaTarefa({ tarefa, acoes }: { tarefa: Tarefa; acoes?: ReactNode }) {
  return (
    <li className="space-y-1.5 py-2.5 text-sm">
      <div className="flex items-baseline gap-2">
        <span
          className={
            tarefa.status === "concluida"
              ? "min-w-0 flex-1 truncate text-muted-foreground line-through"
              : "min-w-0 flex-1 truncate"
          }
        >
          {tarefa.titulo}
        </span>
        {tarefa.prioridade !== undefined && tarefa.prioridade !== "" && (
          <span
            className={`shrink-0 rounded px-1.5 py-0.5 text-[11px] capitalize ${PRIORIDADE[tarefa.prioridade] ?? "bg-muted text-muted-foreground"}`}
          >
            {tarefa.prioridade}
          </span>
        )}
        {tarefa.prazoFatal && (
          <span className="shrink-0 text-[11px] text-destructive">Prazo fatal</span>
        )}
      </div>
      <Detalhe tarefa={tarefa} />
      {tarefa.prazo !== undefined && (
        <span className="block text-xs text-muted-foreground tabular-nums">
          Prazo {diaEHora(tarefa.prazo)}
        </span>
      )}
      {acoes}
    </li>
  );
}

function maisDias(dia: string, n: number): string {
  const d = new Date(`${dia}T12:00:00Z`);
  d.setUTCDate(d.getUTCDate() + n);
  return d.toISOString().slice(0, 10);
}

function passa(t: Tarefa, filtro: FiltroDaLista, hoje: string): boolean {
  const dia = t.prazo === undefined ? undefined : diaEmSaoPaulo(t.prazo);
  switch (filtro) {
    case "hoje":
      return dia === hoje;
    case "amanha":
      return dia === maisDias(hoje, 1);
    case "semana":
      return dia !== undefined && dia >= hoje && dia <= maisDias(hoje, 7);
    case "pendentes":
      return t.status !== "concluida";
    case "concluidas":
      return t.status === "concluida";
    case "prazo_fatal":
      return t.prazoFatal;
    default:
      return true;
  }
}

function Filtros(p: { filtro: FiltroDaLista; aoFiltrar: (f: FiltroDaLista) => void }) {
  return (
    <div className="flex flex-wrap gap-2" role="group" aria-label="Filtro">
      {FILTROS.map(([valor, rotulo]) => (
        <button
          key={valor}
          type="button"
          aria-pressed={p.filtro === valor}
          onClick={() => p.aoFiltrar(valor)}
          className={
            p.filtro === valor
              ? "h-8 rounded-lg border border-primary bg-primary px-3 text-sm text-primary-foreground"
              : "h-8 rounded-lg border bg-card px-3 text-sm"
          }
        >
          {rotulo}
        </button>
      ))}
    </div>
  );
}

function Busca(p: {
  busca: string;
  aoBuscar: (v: string) => void;
  area: string;
  aoEscolherArea: (v: string) => void;
  areas: readonly string[];
}) {
  return (
    <div className="flex flex-wrap gap-2">
      <Input
        aria-label="Buscar tarefa"
        placeholder="Buscar por tarefa, cliente ou processo"
        className="min-w-0 flex-1"
        value={p.busca}
        onChange={(e) => p.aoBuscar(e.target.value)}
      />
      <select
        aria-label="Área do direito"
        value={p.area}
        onChange={(e) => p.aoEscolherArea(e.target.value)}
        className="h-9 rounded-md border bg-card px-3 text-sm"
      >
        <option value="">Todas as áreas</option>
        {p.areas.map((a) => (
          <option key={a} value={a}>
            {a}
          </option>
        ))}
      </select>
    </div>
  );
}

function Resultado({ lista }: { lista: readonly Tarefa[] }) {
  const slots = useSlots();
  if (lista.length === 0) {
    return (
      <p className={`py-12 text-center ${VAZIO}`}>Nenhuma tarefa encontrada para este filtro.</p>
    );
  }
  return (
    <ul className="divide-y border-t">
      {lista.map((t) => (
        <LinhaDaTarefa
          key={t.tarefaId}
          tarefa={t}
          acoes={slots.acoesDaTarefa?.({ id: t.tarefaId, status: t.status })}
        />
      ))}
    </ul>
  );
}

function areasDe(tarefas: readonly Tarefa[]): string[] {
  const areas = tarefas.map((t) => t.area).filter((a): a is string => a !== undefined && a !== "");
  return [...new Set(areas)].sort();
}

export function ListaDeTarefas(p: {
  tarefas: readonly Tarefa[];
  filtro: FiltroDaLista;
  aoFiltrar: (f: FiltroDaLista) => void;
}) {
  const [busca, setBusca] = useState("");
  const [area, setArea] = useState("");
  const [hoje] = useState(() => diaEmSaoPaulo(new Date()));
  const q = busca.trim().toLowerCase();
  const lista = p.tarefas.filter(
    (t) =>
      passa(t, p.filtro, hoje) &&
      (area === "" || t.area === area) &&
      (q === "" ||
        [t.titulo, t.cliente?.nome, t.numeroProcesso].some((x) => x?.toLowerCase().includes(q))),
  );
  return (
    <div className="space-y-4">
      <Filtros filtro={p.filtro} aoFiltrar={p.aoFiltrar} />
      <Busca
        busca={busca}
        aoBuscar={setBusca}
        area={area}
        aoEscolherArea={setArea}
        areas={areasDe(p.tarefas)}
      />
      <Resultado lista={lista} />
    </div>
  );
}
