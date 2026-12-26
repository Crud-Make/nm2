import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { EstadoErro, Esqueleto } from "@/ui/estado";

import { useMarcarTarefa, useMetas, type TarefaMeta } from "../api/metas";
import type { PainelFinanceiro } from "../api/painel";
import { dinheiro, percentual } from "../formatacao";
import { nomeDoPeriodo } from "../periodos";
import { DefinirMeta } from "./definir-meta";

type Meta = NonNullable<PainelFinanceiro["meta"]>;

function erroDaMarca(erro: unknown): string {
  return ehStatus(erro, 403)
    ? "Só o responsável ou o administrador marca esta tarefa."
    : "Não foi possível marcar. Tente de novo.";
}

function Descricao({ t, minha }: { t: TarefaMeta; minha: boolean }) {
  return (
    <span className="min-w-0 flex-1">
      <span
        className={`block truncate text-[13px] ${t.concluida ? "text-muted-foreground line-through" : ""}`}
      >
        {t.descricao}
      </span>
      <span className="block truncate text-xs text-muted-foreground">
        {t.responsavel?.nome ?? "Sem responsável"}
        {minha && " · você"}
        {t.valorEsperadoCentavos !== null && ` · ${dinheiro(t.valorEsperadoCentavos)}`}
      </span>
    </span>
  );
}

function Tarefa({ t, podeMarcar, minha }: { t: TarefaMeta; podeMarcar: boolean; minha: boolean }) {
  const marcar = useMarcarTarefa();
  const destaque = minha && !t.concluida ? "border-l-2 border-l-primary" : "";
  return (
    <li className={`flex flex-col gap-0.5 py-1 pl-2 ${destaque}`}>
      <label className="flex items-center gap-2">
        <input
          type="checkbox"
          className="size-4 shrink-0"
          checked={t.concluida}
          disabled={!podeMarcar || marcar.isPending}
          title={podeMarcar ? undefined : "Só o responsável ou o administrador marca esta tarefa"}
          onChange={(e) => marcar.mutate({ id: t.id, concluida: e.target.checked })}
        />
        <Descricao t={t} minha={minha} />
      </label>
      {marcar.isError && (
        <p role="alert" className="text-xs text-destructive">
          {erroDaMarca(marcar.error)}
        </p>
      )}
    </li>
  );
}

function ListaDasTarefas(p: { tarefas: readonly TarefaMeta[]; admin: boolean; euId: string }) {
  if (p.tarefas.length === 0) {
    return (
      <p className="text-xs text-muted-foreground">
        {p.admin
          ? "Nenhuma tarefa distribuída. Use Definir meta para dividir o trabalho."
          : "Nenhuma tarefa distribuída ainda."}
      </p>
    );
  }
  return (
    <ul className="flex flex-col divide-y divide-border">
      {p.tarefas.map((t) => {
        const minha = t.responsavel?.id === p.euId;
        return <Tarefa key={t.id} t={t} minha={minha} podeMarcar={p.admin || minha} />;
      })}
    </ul>
  );
}

function Tarefas(p: { painel: PainelFinanceiro; meta: Meta; admin: boolean; euId: string }) {
  const metas = useMetas(p.painel.periodo);
  if (metas.isPending) return <Esqueleto className="h-16 w-full" />;
  if (metas.isError) {
    return (
      <EstadoErro
        mensagem="Não deu para carregar as tarefas da meta."
        aoTentar={() => void metas.refetch()}
      />
    );
  }
  const achada = metas.data.find((m) => m.id === p.meta.id);
  const tarefas = achada?.tarefas ?? [];
  const feitas = tarefas.filter((t) => t.concluida).length;
  return (
    <div className="flex flex-col gap-2">
      {achada?.observacao && <p className="text-xs text-muted-foreground">{achada.observacao}</p>}
      <div className="flex items-baseline justify-between">
        <p className="text-xs font-medium">Quem faz o quê</p>
        {tarefas.length > 0 && (
          <p className="text-xs text-muted-foreground tabular-nums">
            {feitas} de {tarefas.length} feitas
          </p>
        )}
      </div>
      <ListaDasTarefas tarefas={tarefas} admin={p.admin} euId={p.euId} />
    </div>
  );
}

function Barra({ pct, batida }: { pct: number; batida: boolean }) {
  const largura = Math.min(100, pct);
  return (
    <div
      role="progressbar"
      aria-label="Progresso da meta"
      aria-valuenow={largura}
      aria-valuemin={0}
      aria-valuemax={100}
      className="h-2 overflow-hidden rounded-full bg-muted"
    >
      <div
        className={`h-full rounded-full ${batida ? "bg-emerald-700" : "bg-primary"}`}
        style={{ width: `${largura}%` }}
      />
    </div>
  );
}

function Falta({ meta }: { meta: Meta }) {
  if (meta.faltaCentavos === 0) return <p className="text-xs text-emerald-700">Meta batida.</p>;
  const porDia = meta.faltaPorDiaUtilCentavos;
  return (
    <p className="text-xs text-muted-foreground">
      Faltam{" "}
      <span className="font-medium text-foreground tabular-nums">
        {dinheiro(meta.faltaCentavos)}
      </span>
      {porDia !== null && (
        <>
          {" "}
          · cerca de{" "}
          <span className="font-medium text-foreground tabular-nums">{dinheiro(porDia)}</span> por
          dia útil
        </>
      )}
    </p>
  );
}

function Progresso({ painel, meta }: { painel: PainelFinanceiro; meta: Meta }) {
  const pct = percentual(painel.recebidoCentavos, meta.valorAlvoCentavos);
  const batida = meta.faltaCentavos === 0;
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-end justify-between gap-3">
        <p
          className={`text-2xl leading-none font-semibold tabular-nums ${batida ? "text-emerald-700" : ""}`}
        >
          {pct}%
        </p>
        <p className="text-right text-xs text-muted-foreground tabular-nums">
          <span className="font-medium text-foreground">{dinheiro(painel.recebidoCentavos)}</span>
          <br />
          de {dinheiro(meta.valorAlvoCentavos)}
        </p>
      </div>
      <Barra pct={pct} batida={batida} />
      <Falta meta={meta} />
    </div>
  );
}

// a meta do período do painel e quem faz o quê para chegar nela (spec 038, itens 18 a 21)
export function MetaDoPeriodo(p: { painel: PainelFinanceiro; admin: boolean; euId: string }) {
  const [editando, setEditando] = useState(false);
  const { painel } = p;
  const meta = painel.meta;
  return (
    <section className="flex flex-col gap-2">
      <header className="flex items-center justify-between gap-2">
        <div>
          <h3 className="text-sm font-semibold">Meta e equipe</h3>
          <p className="text-xs text-muted-foreground">
            {nomeDoPeriodo(painel.periodo, painel.inicio)}
          </p>
        </div>
        {p.admin && (
          <Button variante="contorno" className="h-7 px-2.5 text-xs" onClick={() => setEditando(true)}>
            Definir meta
          </Button>
        )}
      </header>
      {meta === null ? (
        <p className="text-sm text-muted-foreground">
          {p.admin
            ? "Nenhuma meta para este período. Defina quanto o escritório quer receber e distribua as tarefas."
            : "Nenhuma meta para este período. Quando o administrador definir, ela aparece aqui com a sua parte."}
        </p>
      ) : (
        <>
          <Progresso painel={painel} meta={meta} />
          <Tarefas painel={painel} meta={meta} admin={p.admin} euId={p.euId} />
        </>
      )}
      {editando && (
        <DefinirMeta periodoInicial={painel.periodo} aoFechar={() => setEditando(false)} />
      )}
    </section>
  );
}
