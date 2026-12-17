import { cn } from "cn";
import type { ReactNode } from "react";

import { useContador } from "./movimento";

export type Tom = "royal" | "eletrico" | "skyline" | "gelo";

interface QuadroProps {
  titulo: string;
  tom: Tom;
  acao: { rotulo: string; para: string };
  children: ReactNode;
}

export function Quadro({ titulo, tom, acao, children }: QuadroProps) {
  return (
    <section aria-label={titulo} data-tom={tom} className="semana-quadro flex flex-col gap-4 p-5">
      <header className="flex items-baseline justify-between gap-3">
        <h2 className="semana-titulo text-sm font-semibold">{titulo}</h2>
        <a href={acao.para} className="semana-link text-xs font-medium">
          {acao.rotulo}
        </a>
      </header>
      {children}
    </section>
  );
}

// número que conta do 0 ao valor; o texto final fica no aria-label para leitor de tela
export function Numero({
  valor,
  formatar = String,
  className,
}: {
  valor: number;
  formatar?: (n: number) => string;
  className?: string;
}) {
  const atual = useContador(valor);
  return (
    <span className={cn("semana-numero font-semibold", className)} aria-label={formatar(valor)}>
      <span aria-hidden>{formatar(atual)}</span>
    </span>
  );
}

type Alerta = "atencao" | "erro";
const COR_ALERTA: Record<Alerta, string> = {
  atencao: "semana-atencao",
  erro: "semana-erro",
};

export function Contagem({
  rotulo,
  valor,
  alerta,
  formatar,
}: {
  rotulo: string;
  valor: number;
  alerta?: Alerta;
  formatar?: (n: number) => string;
}) {
  const emAlerta = alerta !== undefined && valor > 0;
  return (
    <div className="min-w-0">
      <Numero
        valor={valor}
        formatar={formatar}
        className={cn("block text-xl leading-tight", emAlerta && COR_ALERTA[alerta])}
      />
      <span className={cn("text-xs", emAlerta ? COR_ALERTA[alerta] : "semana-suave")}>
        {rotulo}
      </span>
    </div>
  );
}

const R = 30;
const C = 2 * Math.PI * R;

// anel de progresso que desenha de 0 até a fração
export function Anel({ feitas, total, rotulo }: { feitas: number; total: number; rotulo: string }) {
  const fracao = total > 0 ? feitas / total : 0;
  const pct = Math.round(fracao * 100);
  return (
    <div className="relative size-[76px] shrink-0" role="img" aria-label={`${rotulo}: ${pct}%`}>
      <svg viewBox="0 0 76 76" className="size-full -rotate-90">
        <circle cx="38" cy="38" r={R} fill="none" stroke="var(--s-trilho)" strokeWidth="7" />
        <circle
          cx="38"
          cy="38"
          r={R}
          fill="none"
          stroke="var(--tom)"
          strokeWidth="7"
          strokeLinecap="round"
          strokeDasharray={C}
          strokeDashoffset={C * (1 - fracao)}
          className="semana-desenha"
          style={{
            ["--semana-de" as string]: C,
            transition: "stroke-dashoffset 700ms ease",
          }}
        />
      </svg>
      <span className="absolute inset-0 grid place-items-center text-sm font-semibold tabular-nums">
        <Numero valor={pct} formatar={(n) => `${n}%`} />
      </span>
    </div>
  );
}

export function AoVivo({ atualizadoEm }: { atualizadoEm: string }) {
  return (
    <p className="semana-suave flex items-center gap-2 text-xs">
      <span className="semana-vivo size-2 rounded-full bg-[var(--s-skyline)]" aria-hidden />
      Ao vivo · atualizado {atualizadoEm}
    </p>
  );
}
