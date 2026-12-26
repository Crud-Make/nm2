import { Fragment, useState } from "react";

import { cn } from "cn";

import type { Honorario } from "../api/honorarios";
import { contarVencidas, dinheiro, percentual, recebido } from "../formatacao";
import { CancelarHonorario, CancelarParcela } from "./cancelar";
import { Icone } from "./icones";
import { LinhaDaParcela } from "./linha-da-parcela";

export function CartaoDoHonorario({
  honorario,
  admin,
  destaque,
}: {
  honorario: Honorario;
  admin: boolean;
  destaque?: string;
}) {
  const [aberto, setAberto] = useState(() => honorario.parcelas.some((p) => p.id === destaque));
  const pago = recebido(honorario.parcelas);
  return (
    <div className="bg-card">
      <button
        type="button"
        aria-expanded={aberto}
        onClick={() => setAberto((v) => !v)}
        className="flex h-10 w-full min-w-0 items-center gap-3 px-3 text-left hover:bg-pairar"
      >
        <Icone
          nome="chevron"
          className={cn("size-4 shrink-0 text-muted-foreground", aberto && "rotate-180")}
        />
        <Identidade honorario={honorario} />
        <Selos atrasos={contarVencidas(honorario.parcelas)} situacao={honorario.situacao} />
        <Totais honorario={honorario} pago={pago} />
      </button>
      {honorario.forma !== "exito" && (
        <Barra pct={percentual(pago, honorario.valorTotalCentavos)} />
      )}
      {aberto && <Detalhe honorario={honorario} admin={admin} destaque={destaque} />}
    </div>
  );
}

function Identidade({ honorario }: { honorario: Honorario }) {
  const tel = honorario.contato.telefone;
  return (
    // uma linha só: nome, telefone e descrição; o resto corta com "…"
    <p className="min-w-0 flex-1 truncate text-[13px]" title={honorario.descricao}>
      <span className="font-medium">{honorario.contato.nome}</span>
      {tel !== undefined && tel !== "" && (
        <>
          <Ponto />
          <span className="text-xs text-muted-foreground tabular-nums">{tel}</span>
        </>
      )}
      <Ponto />
      <span className="text-xs text-muted-foreground">{honorario.descricao}</span>
    </p>
  );
}

function Ponto() {
  return <span className="text-xs text-muted-foreground"> · </span>;
}

function Selos({ atrasos, situacao }: { atrasos: number; situacao: Honorario["situacao"] }) {
  return (
    <>
      {atrasos > 0 && (
        <span className="shrink-0 rounded-md border border-destructive/40 px-1.5 text-[10px] font-normal text-destructive">
          {atrasos} vencida{atrasos > 1 ? "s" : ""}
        </span>
      )}
      {situacao === "quitado" && <SeloSituacao texto="quitado" certo />}
      {situacao === "cancelado" && <SeloSituacao texto="cancelado" />}
    </>
  );
}

function SeloSituacao({ texto, certo = false }: { texto: string; certo?: boolean }) {
  return (
    <span
      className={cn(
        "shrink-0 rounded-md border px-1.5 text-[10px] font-normal",
        certo
          ? "border-emerald-700/40 text-emerald-700 dark:text-emerald-400"
          : "border-border text-muted-foreground",
      )}
    >
      {texto}
    </span>
  );
}

function Totais({ honorario, pago }: { honorario: Honorario; pago: number }) {
  return (
    <div className="flex shrink-0 items-baseline gap-2 text-right">
      <p className="w-28 text-[11px] text-muted-foreground tabular-nums">
        {honorario.forma === "exito" ? "só no êxito" : `${dinheiro(pago)} recebido`}
      </p>
      <p className="w-24 text-[13px] font-semibold tabular-nums">
        {dinheiro(honorario.valorTotalCentavos)}
      </p>
    </div>
  );
}

function Barra({ pct }: { pct: number }) {
  return (
    <div className="-mt-1 px-3 pb-1.5" aria-hidden>
      <div className="h-0.5 overflow-hidden rounded-full bg-muted">
        <div className="h-full bg-emerald-700 dark:bg-emerald-400" style={{ width: `${pct}%` }} />
      </div>
    </div>
  );
}

function Detalhe({
  honorario,
  admin,
  destaque,
}: {
  honorario: Honorario;
  admin: boolean;
  destaque?: string;
}) {
  const cancelavel = admin && honorario.situacao === "ativo";
  if (honorario.parcelas.length === 0) {
    return (
      <div className="flex flex-col gap-1 px-3 pb-2">
        <p className="mt-1 rounded-md bg-muted/40 p-3 text-xs text-muted-foreground">
          Honorário por êxito — o valor entra quando o resultado sair.
        </p>
        {cancelavel && <CancelarHonorario id={honorario.id} />}
      </div>
    );
  }
  return (
    <div className="flex flex-col gap-1 px-3 pb-2 pl-10">
      {honorario.parcelas.map((p) => (
        <Fragment key={p.id}>
          <div
            aria-current={p.id === destaque ? "true" : undefined}
            className={cn(p.id === destaque && "rounded-lg ring-2 ring-primary")}
          >
            <LinhaDaParcela parcela={p} bloqueada={honorario.situacao === "cancelado"} />
          </div>
          {cancelavel && p.situacao === "aberta" && <CancelarParcela id={p.id} numero={p.numero} />}
        </Fragment>
      ))}
      {honorario.observacao !== undefined && honorario.observacao !== "" && (
        <p className="pt-1 text-xs text-muted-foreground">{honorario.observacao}</p>
      )}
      {cancelavel && <CancelarHonorario id={honorario.id} />}
    </div>
  );
}
