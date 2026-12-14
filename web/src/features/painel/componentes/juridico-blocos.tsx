import { cn } from "cn";

import type { PainelJuridico } from "../api/juridico";
import { diaEHora, dinheiroCompacto } from "../formatacao";
import { Bloco, LinkDoBloco } from "./pecas";

export const VAZIO = "text-sm text-muted-foreground";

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
            <li key={a.id} className="space-y-1 py-2.5 text-sm">
              <div className="flex items-start gap-2">
                <span
                  className={cn(
                    "min-w-0 flex-1 font-medium",
                    a.gravidade === "critico" && "text-destructive",
                  )}
                >
                  {a.titulo}
                </span>
                <span
                  className={`shrink-0 rounded px-1.5 py-0.5 text-[11px] ${TOM_DO_AVISO[a.gravidade]}`}
                >
                  {NOME_DA_GRAVIDADE[a.gravidade]}
                </span>
              </div>
              {a.corpo !== undefined && a.corpo !== "" && (
                <p className="line-clamp-2 text-xs text-muted-foreground">{a.corpo}</p>
              )}
              <p className="text-[11px] text-muted-foreground tabular-nums">
                {diaEHora(a.criadoEm)}
              </p>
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
  const rec = escritorio.recebimentosAguardando;
  const itens: [string, string, string?][] = [
    ["Processos parados 30+ dias", String(escritorio.processosParados)],
    ["Audiências hoje", String(escritorio.audienciasHoje)],
    [
      "Recebimentos aguardando",
      rec === undefined ? "—" : String(rec.total),
      rec === undefined || rec.total === 0 ? undefined : dinheiroCompacto(rec.centavos),
    ],
    [
      "Top colaborador",
      top === undefined ? "—" : top.nome,
      top === undefined ? undefined : `${top.concluidas} de ${top.total} concluídas`,
    ],
  ];
  return (
    <Bloco
      icone="funil"
      titulo="Painel do Escritório"
      subtitulo="Visão completa, visível só para administradores"
    >
      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
        {itens.map(([rotulo, valor, detalhe]) => (
          <div key={rotulo} className="rounded-lg border p-3">
            <p className="text-xs text-muted-foreground">{rotulo}</p>
            <p className="mt-1 truncate text-xl font-semibold tabular-nums">{valor}</p>
            {detalhe !== undefined && (
              <p className="text-[11px] text-muted-foreground">{detalhe}</p>
            )}
          </div>
        ))}
      </div>
    </Bloco>
  );
}
