import { cn } from "cn";

import { Carregando, EstadoErro, Esqueleto } from "@/ui/estado";

import { useProximaAudiencia, type AudienciaDaLista } from "../api/audiencias";
import { dataDaSaudacao, diaEmSaoPaulo, hora } from "../formatacao";
import { Icone } from "./icones";
import { useSlots } from "./slots";

const BOTAO = "inline-flex h-8 items-center gap-1 rounded-lg border px-3 text-sm hover:bg-muted";

function diasAte(dataHora: string): number {
  const alvo = Date.parse(`${diaEmSaoPaulo(dataHora)}T00:00:00Z`);
  const hoje = Date.parse(`${diaEmSaoPaulo(new Date())}T00:00:00Z`);
  return Math.max(0, Math.round((alvo - hoje) / 86_400_000));
}

// NM ONE ProximaAudienciaCard: vermelho hoje/amanhã, âmbar até 7 dias, azul depois
function tomDosDias(dias: number): string {
  if (dias <= 1) return "bg-destructive/10 text-destructive";
  if (dias <= 7) return "bg-amber-500/10 text-amber-700 dark:text-amber-400";
  return "bg-sky-500/10 text-sky-700 dark:text-sky-400";
}

function Dias({ dias }: { dias: number }) {
  return (
    <div
      className={cn(
        "grid size-20 shrink-0 place-items-center content-center rounded-xl",
        tomDosDias(dias),
      )}
    >
      {dias === 0 ? (
        <span className="text-lg font-semibold">Hoje</span>
      ) : (
        <>
          <span className="text-3xl leading-none font-semibold tabular-nums">{dias}</span>
          <span className="mt-1 text-[11px]">{dias === 1 ? "dia" : "dias"}</span>
        </>
      )}
    </div>
  );
}

function Anel({ pct }: { pct: number }) {
  const r = 22;
  const volta = 2 * Math.PI * r;
  return (
    <div className="relative grid size-14 shrink-0 place-items-center" title="Preparo da audiência">
      <svg viewBox="0 0 52 52" className="absolute inset-0 size-14 -rotate-90" aria-hidden>
        <circle cx="26" cy="26" r={r} fill="none" strokeWidth="4" className="stroke-muted" />
        <circle
          cx="26"
          cy="26"
          r={r}
          fill="none"
          strokeWidth="4"
          strokeLinecap="round"
          className={pct >= 100 ? "stroke-emerald-600" : "stroke-primary"}
          strokeDasharray={volta}
          strokeDashoffset={volta * (1 - Math.min(100, pct) / 100)}
        />
      </svg>
      <span className="text-xs font-medium tabular-nums">{pct}%</span>
      <span className="sr-only">de preparo</span>
    </div>
  );
}

const TIPOS: Record<string, string> = {
  conciliacao: "Conciliação",
  mediacao: "Mediação",
  instrucao_julgamento: "Instrução e Julgamento",
  una: "Una",
  inicial: "Inicial",
  justificacao: "Justificação",
  custodia: "Custódia",
};

// o tipo é chave da lista do escritório; os conhecidos com acento, os demais pela própria chave
function nomeDoTipo(tipo: string): string {
  const conhecido = TIPOS[tipo];
  if (conhecido !== undefined) return conhecido;
  const t = tipo.replaceAll("_", " ");
  return t.charAt(0).toUpperCase() + t.slice(1);
}

function Detalhes({ a }: { a: AudienciaDaLista }) {
  const slots = useSlots();
  const dias = diasAte(a.dataHora);
  return (
    <div className="space-y-4">
      <div className="flex flex-wrap items-center gap-4">
        <Dias dias={dias} />
        <div className="min-w-0 flex-1 space-y-1">
          <p className="truncate text-base font-semibold">
            {nomeDoTipo(a.tipo)} · {a.cliente.nome}
          </p>
          <p className="text-sm text-muted-foreground">
            {dataDaSaudacao(diaEmSaoPaulo(a.dataHora))} às {hora(a.dataHora)}
          </p>
          <div className="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
            {a.numeroProcesso !== undefined && <span>Processo {a.numeroProcesso}</span>}
            {a.local !== undefined && a.local !== "" && (
              <span className="inline-flex items-center gap-1">
                <Icone nome="local" className="size-3.5" />
                {a.local}
              </span>
            )}
            {a.link !== undefined && a.link !== "" && (
              <span className="inline-flex items-center gap-1">
                <Icone nome="video" className="size-3.5" />
                por vídeo
              </span>
            )}
          </div>
        </div>
        <Anel pct={a.preparo} />
        <a href={`/audiencias/${a.id}`} className={BOTAO}>
          Abrir audiência
          <Icone nome="seta" className="size-3.5" />
        </a>
      </div>
      {slots.preparoDaAudiencia?.({ audienciaId: a.id })}
    </div>
  );
}

export function ProximaAudienciaCard() {
  const consulta = useProximaAudiencia();
  return (
    <section className="min-w-0 rounded-xl border bg-card p-4">
      <h2 className="mb-3 text-sm font-semibold">Próxima audiência</h2>
      {consulta.isPending && (
        <Carregando rotulo="Carregando a próxima audiência">
          <Esqueleto className="h-20" />
        </Carregando>
      )}
      {consulta.isError && (
        <EstadoErro
          mensagem="Não deu para carregar a próxima audiência."
          aoTentar={() => void consulta.refetch()}
        />
      )}
      {consulta.data === null && (
        <div className="flex flex-wrap items-center justify-between gap-3">
          <p className="text-sm text-muted-foreground">Nenhuma audiência marcada.</p>
          <a href="/audiencias" className={BOTAO}>
            Audiências
          </a>
        </div>
      )}
      {consulta.data != null && <Detalhes a={consulta.data} />}
    </section>
  );
}
