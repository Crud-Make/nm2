import { diaEHora } from "../formatacao";
import { linkDaTarefa, pendenciasPorPessoa, pendentes, type Tarefa } from "./pendencias";
import { Grupo, VAZIO } from "./quadro";

const POR_PESSOA = 3;
const MINHAS = 6;

function LinkDaTarefa({ tarefa, compacta }: { tarefa: Tarefa; compacta?: boolean }) {
  return (
    <li>
      <a
        href={linkDaTarefa(tarefa.tarefaId)}
        className={
          compacta === true
            ? "flex items-baseline gap-2 rounded px-2 py-0.5 text-xs text-texto-2 hover:bg-pairar hover:text-foreground"
            : "flex items-baseline gap-2 rounded-lg px-2 py-1.5 text-sm hover:bg-pairar"
        }
      >
        <span className="min-w-0 flex-1 truncate">{tarefa.titulo}</span>
        {tarefa.prazo !== undefined && (
          <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
            {diaEHora(tarefa.prazo)}
          </span>
        )}
      </a>
    </li>
  );
}

// admin: cada pessoa da equipe com quantas tem e as mais urgentes por prazo
function PorPessoa({ tarefas }: { tarefas: readonly Tarefa[] }) {
  const grupos = pendenciasPorPessoa(tarefas);
  if (grupos.length === 0) return <p className={VAZIO}>Ninguém da equipe tem tarefa pendente.</p>;
  return (
    <ul className="divide-y">
      {grupos.map((g) => (
        <li key={g.chave} className="py-2" aria-label={`Pendências de ${g.nome}`}>
          <div className="flex items-center gap-2 px-2">
            <span className="min-w-0 flex-1 truncate text-sm font-medium">{g.nome}</span>
            {g.fatais > 0 && (
              <span className="shrink-0 text-[11px] font-medium text-destructive">
                {g.fatais} {g.fatais === 1 ? "fatal" : "fatais"}
              </span>
            )}
            <span className="min-w-8 shrink-0 rounded-md bg-muted px-2 py-0.5 text-center text-xs font-semibold tabular-nums">
              {g.tarefas.length}
            </span>
          </div>
          <ul className="mt-1">
            {g.tarefas.slice(0, POR_PESSOA).map((t) => (
              <LinkDaTarefa key={t.tarefaId} tarefa={t} compacta />
            ))}
          </ul>
          {g.tarefas.length > POR_PESSOA && (
            <p className="px-2 text-[11px] text-muted-foreground">
              e mais {g.tarefas.length - POR_PESSOA} na lista completa
            </p>
          )}
        </li>
      ))}
    </ul>
  );
}

// atendente: as próprias, sem repetir os prazos fatais já listados acima
function Minhas({ tarefas }: { tarefas: readonly Tarefa[] }) {
  const abertas = pendentes(tarefas);
  const lista = abertas.filter((t) => !t.prazoFatal);
  if (lista.length === 0) {
    return (
      <p className={VAZIO}>
        {abertas.length === 0
          ? "Nenhuma tarefa pendente."
          : "Nenhuma tarefa pendente além dos prazos fatais."}
      </p>
    );
  }
  return (
    <ul>
      {lista.slice(0, MINHAS).map((t) => (
        <LinkDaTarefa key={t.tarefaId} tarefa={t} />
      ))}
    </ul>
  );
}

export function TarefasPendentes(p: { tarefas: readonly Tarefa[]; admin: boolean; total: number }) {
  return (
    <Grupo
      titulo={p.admin ? "Tarefas pendentes por pessoa" : "Minhas tarefas pendentes"}
      contagem={p.total}
    >
      {p.admin ? <PorPessoa tarefas={p.tarefas} /> : <Minhas tarefas={p.tarefas} />}
    </Grupo>
  );
}
