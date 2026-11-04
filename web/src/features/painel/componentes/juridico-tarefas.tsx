import { useState } from "react";

import type { components } from "@/api/esquema";
import { Input } from "@/ui/input";

import type { PainelJuridico } from "../api/juridico";
import { diaEHora, diaEmSaoPaulo } from "../formatacao";
import { VAZIO } from "./juridico-blocos";
import { Bloco, LinkDoBloco } from "./pecas";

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

function LinhaDaTarefa({ tarefa }: { tarefa: Tarefa }) {
  return (
    <li className="flex items-baseline gap-3 py-2 text-sm">
      <span
        className={
          tarefa.status === "concluida"
            ? "min-w-0 flex-1 truncate text-muted-foreground line-through"
            : "min-w-0 flex-1 truncate"
        }
      >
        {tarefa.titulo}
      </span>
      {tarefa.prazoFatal && <span className="text-[11px] text-destructive">Prazo fatal</span>}
      {tarefa.prazo !== undefined && (
        <span className="text-xs text-muted-foreground tabular-nums">{diaEHora(tarefa.prazo)}</span>
      )}
    </li>
  );
}

export function MinhasTarefas({ dados }: { dados: PainelJuridico }) {
  return (
    <Bloco
      icone="recibo"
      titulo="Minhas Tarefas"
      acao={<LinkDoBloco href="/tarefas">Ver tarefas</LinkDoBloco>}
    >
      {dados.minhasPendentes.length === 0 ? (
        <p className={VAZIO}>Nenhuma tarefa pendente.</p>
      ) : (
        <ul className="divide-y">
          {dados.minhasPendentes.map((t) => (
            <LinhaDaTarefa key={t.tarefaId} tarefa={t} />
          ))}
        </ul>
      )}
    </Bloco>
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

export function ListaDeTarefas(p: {
  tarefas: readonly Tarefa[];
  filtro: FiltroDaLista;
  aoFiltrar: (f: FiltroDaLista) => void;
}) {
  const [busca, setBusca] = useState("");
  const [hoje] = useState(() => diaEmSaoPaulo(new Date()));
  const q = busca.trim().toLowerCase();
  const lista = p.tarefas.filter(
    (t) => passa(t, p.filtro, hoje) && (q === "" || t.titulo.toLowerCase().includes(q)),
  );
  return (
    <div className="space-y-4">
      <Filtros filtro={p.filtro} aoFiltrar={p.aoFiltrar} />
      <Input
        aria-label="Buscar tarefa"
        placeholder="Buscar por tarefa"
        value={busca}
        onChange={(e) => setBusca(e.target.value)}
      />
      {lista.length === 0 ? (
        <p className={`py-12 text-center ${VAZIO}`}>Nenhuma tarefa encontrada para este filtro.</p>
      ) : (
        <ul className="divide-y rounded-xl border bg-card px-4">
          {lista.map((t) => (
            <LinhaDaTarefa key={t.tarefaId} tarefa={t} />
          ))}
        </ul>
      )}
    </div>
  );
}
