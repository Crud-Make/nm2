import type { PainelJuridico } from "../api/juridico";
import { diaEHora, diasQueFaltam, hora } from "../formatacao";
import { Bloco, LinkDoBloco } from "./pecas";

export const VAZIO = "text-sm text-muted-foreground";

export function ProximaAudiencia({ dados }: { dados: PainelJuridico }) {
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
    </Bloco>
  );
}

export function AgendaDeHoje({ dados }: { dados: PainelJuridico }) {
  return (
    <Bloco icone="calendario" titulo="Audiências de hoje">
      {dados.audienciasHoje.length === 0 ? (
        <p className={VAZIO}>Nenhuma audiência hoje.</p>
      ) : (
        <ul className="divide-y">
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

const TOM_DO_AVISO = {
  informacao: "bg-muted text-muted-foreground",
  atencao: "bg-primary/10 text-primary",
  critico: "bg-destructive/10 text-destructive",
} as const;
const NOME_DA_GRAVIDADE = {
  informacao: "Informação",
  atencao: "Atenção",
  critico: "Crítico",
} as const;

export function Avisos({ dados }: { dados: PainelJuridico }) {
  return (
    <Bloco
      icone="alerta"
      titulo="Avisos"
      acao={<LinkDoBloco href="/avisos">Ver avisos</LinkDoBloco>}
    >
      {dados.avisos.length === 0 ? (
        <p className={VAZIO}>Nenhum aviso no momento.</p>
      ) : (
        <ul className="divide-y">
          {dados.avisos.map((a) => (
            <li key={a.id} className="flex items-center gap-3 py-2 text-sm">
              <span className="min-w-0 flex-1 truncate">{a.titulo}</span>
              <span className={`rounded px-1.5 py-0.5 text-[11px] ${TOM_DO_AVISO[a.gravidade]}`}>
                {NOME_DA_GRAVIDADE[a.gravidade]}
              </span>
            </li>
          ))}
        </ul>
      )}
    </Bloco>
  );
}

export function PainelDoEscritorio({
  escritorio,
}: {
  escritorio: NonNullable<PainelJuridico["escritorio"]>;
}) {
  const top = escritorio.topColaborador;
  const itens: [string, string][] = [
    ["Processos parados 30+ dias", String(escritorio.processosParados)],
    ["Audiências hoje", String(escritorio.audienciasHoje)],
    ["Top colaborador", top === undefined ? "—" : `${top.nome} (${top.concluidas}/${top.total})`],
  ];
  return (
    <Bloco
      icone="funil"
      titulo="Painel do Escritório"
      subtitulo="Visão completa — visível só para administradores"
    >
      <div className="grid gap-4 sm:grid-cols-3">
        {itens.map(([rotulo, valor]) => (
          <div key={rotulo} className="rounded-lg border p-3">
            <p className="text-xs text-muted-foreground">{rotulo}</p>
            <p className="mt-1 truncate text-xl font-semibold tabular-nums">{valor}</p>
          </div>
        ))}
      </div>
    </Bloco>
  );
}
