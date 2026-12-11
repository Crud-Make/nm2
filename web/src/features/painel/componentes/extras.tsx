import { Esqueleto } from "@/ui/estado";

import { useAgendaDeHoje, useTempoMedioDeResposta } from "../api/extras";

const TIPO: Record<string, string> = {
  tarefa: "Tarefa",
  ligacao: "Ligação",
  reuniao: "Reunião",
  compromisso: "Compromisso",
  audiencia: "Audiência",
};

const HORA = new Intl.DateTimeFormat("pt-BR", { hour: "2-digit", minute: "2-digit" });

export function segundosLegiveis(s: number): string {
  const total = Math.round(s);
  if (total < 60) return `${total} s`;
  const min = Math.floor(total / 60);
  if (min < 60) return total % 60 === 0 ? `${min} min` : `${min} min ${total % 60} s`;
  return `${Math.floor(min / 60)} h ${min % 60} min`;
}

export function MiniAgenda() {
  const consulta = useAgendaDeHoje();
  const eventos = [...(consulta.data ?? [])].sort((a, b) =>
    (a.inicio ?? "").localeCompare(b.inicio ?? ""),
  );
  return (
    <section className="rounded-xl border bg-card p-4">
      <div className="flex items-center justify-between">
        <h2 className="text-sm font-medium">Minha agenda de hoje</h2>
        <a href="/agenda" className="text-xs text-primary hover:underline">
          Abrir agenda
        </a>
      </div>
      <div className="mt-2 space-y-1.5">
        {consulta.isPending && <Esqueleto className="h-10" />}
        {consulta.isError && (
          <p className="text-xs text-destructive">Não deu para carregar a agenda de hoje.</p>
        )}
        {consulta.data !== undefined && eventos.length === 0 && (
          <p className="text-xs text-muted-foreground">Nada agendado para hoje.</p>
        )}
        {eventos.map((e) => (
          <div key={e.id} className="flex items-center gap-2 text-xs">
            <span className="w-11 shrink-0 font-mono text-muted-foreground">
              {e.inicio !== undefined ? HORA.format(new Date(e.inicio)) : "--:--"}
            </span>
            <span className={e.tipo === "audiencia" ? "text-destructive" : ""}>
              {TIPO[e.tipo ?? "tarefa"]}
            </span>
            <span className="truncate">{e.descricao}</span>
          </div>
        ))}
      </div>
    </section>
  );
}

export function TempoMedioDeResposta() {
  const consulta = useTempoMedioDeResposta();
  let valor = "Sem atendimento nos últimos 30 dias";
  if (consulta.isPending) valor = "…";
  else if (consulta.isError) valor = "Não deu para carregar";
  else if (consulta.data !== undefined) valor = segundosLegiveis(consulta.data);
  return (
    <div className="rounded-xl border bg-card p-4">
      <p className="text-xs text-muted-foreground">Tempo médio de resposta</p>
      <p className="mt-1 text-2xl font-semibold tabular-nums">{valor}</p>
      <p className="text-xs text-muted-foreground">Primeira resposta ao cliente, últimos 30 dias</p>
    </div>
  );
}
