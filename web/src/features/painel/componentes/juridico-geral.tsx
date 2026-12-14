import { cn } from "cn";

import type { PainelJuridico } from "../api/juridico";
import { diaCurto, diaPorExtenso } from "../formatacao";
import { BarrasVerticais } from "./barras";
import { MinhaAgenda } from "./agenda";
import { Icone, type NomeDoIcone } from "./icones";
import { Avisos, PainelDoEscritorio, VAZIO } from "./juridico-blocos";
import { MinhasTarefas, type FiltroDaLista } from "./juridico-tarefas";
import { LembretesCard } from "./lembretes";
import { Bloco } from "./pecas";

function Numero(p: {
  rotulo: string;
  valor: number;
  tom: string;
  icone: NomeDoIcone;
  aoClicar: () => void;
}) {
  return (
    <button
      type="button"
      onClick={p.aoClicar}
      className="flex min-w-0 items-center gap-3 rounded-xl border bg-card p-4 text-left"
    >
      <span className={cn("grid size-9 shrink-0 place-items-center rounded-lg", p.tom)}>
        <Icone nome={p.icone} className="size-[18px]" />
      </span>
      <span>
        <span className="block text-xs text-muted-foreground">{p.rotulo}</span>
        <span className="mt-1 block text-[28px] font-medium tabular-nums">{p.valor}</span>
      </span>
    </button>
  );
}

function Prazos({ dias }: { dias: PainelJuridico["prazosDuasSemanas"] }) {
  const total = dias.reduce((s, d) => s + d.fatais + d.comuns, 0);
  const fatais = dias.reduce((s, d) => s + d.fatais, 0);
  return (
    <Bloco
      icone="calendario"
      titulo="Prazos das próximas duas semanas"
      tom={fatais > 0 ? "bg-destructive/10 text-destructive" : undefined}
      subtitulo={
        total === 0
          ? "Nenhuma tarefa com prazo marcado nesta janela"
          : `${total} tarefa${total === 1 ? "" : "s"} com prazo · ${fatais} fata${fatais === 1 ? "l" : "is"}`
      }
    >
      {total === 0 ? (
        <p className={`py-6 text-center ${VAZIO}`}>
          Duas semanas sem prazo marcado. Nada vence por aqui.
        </p>
      ) : (
        <BarrasVerticais
          barras={dias.map((d, i) => ({
            rotulo: i === 0 ? "hoje" : diaCurto(d.data),
            dica: `${diaPorExtenso(d.data)}: ${d.fatais} prazo fatal, ${d.comuns} demais prazos`,
            partes: [
              { valor: d.fatais, cor: "fill-destructive" },
              { valor: d.comuns, cor: "fill-primary" },
            ],
          }))}
        />
      )}
    </Bloco>
  );
}

export function AbaGeral(p: {
  dados: PainelJuridico;
  admin: boolean;
  irParaLista: (f: FiltroDaLista) => void;
}) {
  const c = p.dados.contadores;
  return (
    <div className="space-y-4">
      <div className="grid gap-4 sm:grid-cols-3">
        <Numero
          rotulo="Tarefas finalizadas"
          valor={c.finalizadas}
          tom="bg-emerald-500/10 text-emerald-700 dark:text-emerald-400"
          icone="certo"
          aoClicar={() => p.irParaLista("concluidas")}
        />
        <Numero
          rotulo="Tarefas pendentes"
          valor={c.pendentes}
          tom="bg-primary/10 text-primary"
          icone="relogio"
          aoClicar={() => p.irParaLista("pendentes")}
        />
        <Numero
          rotulo="Prazos fatais"
          valor={c.prazoFatal}
          tom="bg-destructive/10 text-destructive"
          icone="alerta"
          aoClicar={() => p.irParaLista("prazo_fatal")}
        />
      </div>
      <Prazos dias={p.dados.prazosDuasSemanas} />
      <div className="grid gap-4 lg:grid-cols-3">
        <MinhasTarefas dados={p.dados} />
        <Avisos dados={p.dados} />
        <MinhaAgenda tarefas={p.dados.tarefas} />
      </div>
      <LembretesCard admin={p.admin} />
      {p.dados.escritorio !== undefined && <PainelDoEscritorio escritorio={p.dados.escritorio} />}
    </div>
  );
}
