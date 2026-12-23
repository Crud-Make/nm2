import { cn } from "cn";
import type { ReactNode } from "react";

import { Icone, type NomeDoIcone } from "./icones";

export function Variacao({ pct }: { pct: number | null }) {
  if (pct === null || pct === 0) return null;
  const subiu = pct > 0;
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1 text-[11px] font-medium tabular-nums",
        subiu ? "text-primary" : "text-destructive",
      )}
    >
      <Icone nome={subiu ? "sobe" : "desce"} className="size-3" />
      {Math.abs(pct)}%
    </span>
  );
}

export function Fio({ dados, cor = "text-primary" }: { dados: readonly number[]; cor?: string }) {
  if (dados.length < 2 || dados.every((v) => v === 0)) return null;
  const max = Math.max(...dados, 1);
  const pontos = dados
    .map((v, i) => {
      const x = (i / (dados.length - 1)) * 100;
      const y = 32 - (v / max) * 28;
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(" ");
  return (
    <svg viewBox="0 0 100 36" className={cn("mt-1.5 h-6 w-full", cor)} aria-hidden>
      <polyline
        fill="none"
        stroke="currentColor"
        strokeWidth="1.75"
        strokeLinejoin="round"
        strokeLinecap="round"
        points={pontos}
      />
    </svg>
  );
}

function Topo({
  rotulo,
  valor,
  icone,
  tom,
  variacao,
}: {
  rotulo: string;
  valor: string;
  icone: NomeDoIcone;
  tom: string;
  variacao?: ReactNode;
}) {
  return (
    <div className="flex min-w-0 items-start gap-3">
      <span className={cn("grid size-8 shrink-0 place-items-center rounded-lg", tom)}>
        <Icone nome={icone} className="size-4" />
      </span>
      <div className="min-w-0 flex-1">
        <p className="truncate text-xs text-muted-foreground">{rotulo}</p>
        <p className="mt-1 truncate text-2xl leading-tight font-medium tabular-nums">{valor}</p>
      </div>
      {variacao}
    </div>
  );
}

export function Cartao({
  href,
  rotulo,
  valor,
  icone,
  tom,
  rodape,
  variacao,
  fio,
  destaque,
  aoClicar,
}: {
  href: string;
  rotulo: string;
  valor: string;
  icone: NomeDoIcone;
  tom: string;
  rodape: string;
  variacao?: ReactNode;
  fio?: ReactNode;
  destaque?: boolean;
  aoClicar?: () => void;
}) {
  return (
    <a
      href={href}
      onClick={aoClicar}
      className={cn(
        "block min-w-0 rounded-lg border bg-card p-3 text-left",
        destaque && "ring-1 ring-primary/25 ring-inset",
      )}
    >
      <Topo rotulo={rotulo} valor={valor} icone={icone} tom={tom} variacao={variacao} />
      <p className="mt-1.5 truncate text-[11px] text-muted-foreground">{rodape}</p>
      {fio}
    </a>
  );
}

export function Bloco({
  icone,
  titulo,
  subtitulo,
  tom = "bg-primary/10 text-primary",
  acao,
  children,
  className,
}: {
  icone: NomeDoIcone;
  titulo: string;
  subtitulo?: string;
  tom?: string;
  acao?: ReactNode;
  children: ReactNode;
  className?: string;
}) {
  return (
    <section className={cn("min-w-0 rounded-lg border bg-card p-3", className)}>
      <div className="flex flex-wrap items-center gap-2.5">
        <span className={cn("grid size-7 shrink-0 place-items-center rounded-md", tom)}>
          <Icone nome={icone} className="size-4" />
        </span>
        <div className="min-w-0 flex-1">
          <h2 className="text-sm leading-tight font-semibold">{titulo}</h2>
          {subtitulo !== undefined && (
            <p className="mt-0.5 text-xs text-muted-foreground">{subtitulo}</p>
          )}
        </div>
        {acao}
      </div>
      <div className="mt-3">{children}</div>
    </section>
  );
}

export function LinkDoBloco({ href, children }: { href: string; children: string }) {
  return (
    <a
      href={href}
      className="inline-flex h-7 items-center text-xs text-texto-2 hover:text-foreground"
    >
      {children}
      <Icone nome="seta" className="ml-1 size-3.5" />
    </a>
  );
}
