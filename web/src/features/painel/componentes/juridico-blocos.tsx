import type { PainelJuridico } from "../api/juridico";
import { diaEHora, diasQueFaltam, hora } from "../formatacao";
import { Bloco, LinkDoBloco } from "./pecas";

const VAZIO = "text-sm text-muted-foreground";

export function Audiencias({ dados }: { dados: PainelJuridico }) {
  const proxima = dados.proximaAudiencia;
  return (
    <Bloco
      icone="calendario"
      titulo="Próxima audiência"
      acao={<LinkDoBloco href="/processos">Ver agenda</LinkDoBloco>}
    >
      {proxima === undefined ? (
        <p className={VAZIO}>Nenhuma audiência marcada.</p>
      ) : (
        <div>
          <p className="text-[28px] font-medium">{diasQueFaltam(proxima.diasQueFaltam)}</p>
          <p className="text-sm text-muted-foreground">
            {diaEHora(proxima.inicio)}
            {proxima.titulo !== undefined && ` · ${proxima.titulo}`}
          </p>
        </div>
      )}
      <h3 className="mt-4 text-xs font-medium text-muted-foreground">Hoje</h3>
      {dados.audienciasHoje.length === 0 ? (
        <p className={VAZIO}>Nenhuma audiência hoje.</p>
      ) : (
        <ul className="mt-1 divide-y">
          {dados.audienciasHoje.map((a) => (
            <li key={a.id} className="flex gap-3 py-2 text-sm">
              <span className="tabular-nums">{hora(a.inicio)}</span>
              <span className="truncate">{a.titulo ?? "Audiência"}</span>
            </li>
          ))}
        </ul>
      )}
    </Bloco>
  );
}

export function PrazosFatais({ dados }: { dados: PainelJuridico }) {
  return (
    <Bloco
      icone="alerta"
      tom="bg-destructive/10 text-destructive"
      titulo="Prazos fatais"
      subtitulo="Vencidos ou em até 48 horas"
      acao={<LinkDoBloco href="/tarefas">Ver tarefas</LinkDoBloco>}
    >
      {dados.prazosFatais.length === 0 ? (
        <p className={VAZIO}>Nenhum prazo fatal.</p>
      ) : (
        <ul className="divide-y">
          {dados.prazosFatais.map((p) => (
            <li key={p.tarefaId} className="flex items-baseline gap-3 py-2 text-sm">
              <span className="min-w-0 flex-1 truncate">{p.titulo}</span>
              {p.responsavel !== undefined && (
                <span className="text-xs text-muted-foreground">{p.responsavel}</span>
              )}
              <span
                className={
                  p.vencido ? "text-xs text-destructive tabular-nums" : "text-xs tabular-nums"
                }
              >
                {p.vencido ? "Vencido" : diaEHora(p.prazo)}
              </span>
            </li>
          ))}
        </ul>
      )}
    </Bloco>
  );
}

export function Avisos({ total }: { total: number }) {
  return (
    <Bloco
      icone="recibo"
      titulo="Avisos abertos"
      acao={<LinkDoBloco href="/avisos">Ver avisos</LinkDoBloco>}
    >
      <p className="text-[28px] font-medium tabular-nums">{total}</p>
    </Bloco>
  );
}

export function ProcessosParados({
  parados,
}: {
  parados: NonNullable<PainelJuridico["processosParados"]>;
}) {
  return (
    <Bloco
      icone="alerta"
      titulo="Processos parados"
      subtitulo="Sem movimentação há 30 dias ou mais"
      acao={<LinkDoBloco href="/processos">Ver processos</LinkDoBloco>}
    >
      <p className="text-[28px] font-medium tabular-nums">{parados.total}</p>
      {parados.lista.length > 0 && (
        <ul className="mt-2 divide-y">
          {parados.lista.map((p) => (
            <li key={p.processoId} className="flex gap-3 py-2 text-sm">
              <span className="min-w-0 flex-1 truncate tabular-nums">{p.numero}</span>
              <span className="text-xs text-muted-foreground">{p.diasParado} dias</span>
            </li>
          ))}
        </ul>
      )}
    </Bloco>
  );
}

export function Produtividade({ dados }: { dados: NonNullable<PainelJuridico["produtividade"]> }) {
  return (
    <Bloco icone="funil" titulo="Produtividade" subtitulo="Neste mês">
      <p className="text-sm">
        Audiências realizadas:{" "}
        <span className="font-medium tabular-nums">{dados.audienciasRealizadas}</span>
      </p>
      {dados.porPessoa.length === 0 ? (
        <p className={`mt-2 ${VAZIO}`}>Nenhuma tarefa concluída no mês.</p>
      ) : (
        <ul className="mt-2 divide-y">
          {dados.porPessoa.map((p) => (
            <li key={p.usuarioId} className="flex gap-3 py-2 text-sm">
              <span className="min-w-0 flex-1 truncate">{p.nome}</span>
              <span className="tabular-nums">{p.tarefasConcluidas} tarefas</span>
            </li>
          ))}
        </ul>
      )}
    </Bloco>
  );
}
