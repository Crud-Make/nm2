import { cn } from "cn";
import type { ComponentProps, ReactNode } from "react";

import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

type PropsDoCampo = ComponentProps<"input"> & {
  rotulo: string;
  dica?: string;
  erro?: string | undefined;
};

// erro do servidor fica embaixo do campo que ele aponta
export function Campo({ rotulo, dica, erro, id, name, ...props }: PropsDoCampo) {
  const idDoCampo = id ?? `calculo-${name ?? rotulo}`;
  return (
    <div className="space-y-1.5">
      <Label htmlFor={idDoCampo} className="text-xs">
        {rotulo}
      </Label>
      <Input
        id={idDoCampo}
        name={name}
        aria-invalid={erro !== undefined}
        className="h-8 tabular-nums"
        {...props}
      />
      {dica !== undefined && <p className="text-[11px] text-muted-foreground">{dica}</p>}
      {erro !== undefined && <p className="text-xs text-destructive">{erro}</p>}
    </div>
  );
}

interface PropsDoInterruptor {
  titulo: string;
  detalhe: string;
  ligado: boolean;
  aoMudar: (ligado: boolean) => void;
}

export function Interruptor({ titulo, detalhe, ligado, aoMudar }: PropsDoInterruptor) {
  return (
    <div className="flex items-center justify-between gap-3">
      <div className="min-w-0">
        <p className="text-sm font-medium">{titulo}</p>
        <p className="mt-0.5 text-[11px] text-muted-foreground">{detalhe}</p>
      </div>
      <button
        type="button"
        role="switch"
        aria-checked={ligado}
        aria-label={titulo}
        onClick={() => aoMudar(!ligado)}
        className={`relative h-5 w-9 shrink-0 rounded-full transition-colors ${ligado ? "bg-canal-acento" : "bg-muted"}`} // unslop-ignore: interruptor é pílula por definição
      >
        <span
          aria-hidden
          className={`absolute top-0.5 left-0.5 size-4 rounded-full bg-card transition-transform ${ligado ? "translate-x-4" : ""}`} // unslop-ignore: botão do interruptor é círculo
        />
      </button>
    </div>
  );
}

export function Cabecalho({ titulo, subtitulo }: { titulo: string; subtitulo: string }) {
  return (
    <div className="min-w-0">
      <h2 className="text-sm leading-none font-semibold">{titulo}</h2>
      <p className="mt-1 text-xs text-muted-foreground">{subtitulo}</p>
    </div>
  );
}

export function Recuado({ children, className = "" }: { children: ReactNode; className?: string }) {
  return <div className={cn("rounded-lg bg-muted/50 p-3", className)}>{children}</div>;
}

export function Destaque({ rotulo, children }: { rotulo: string; children: ReactNode }) {
  return (
    <div className="rounded-lg border p-4 text-center">
      <p className="text-xs text-muted-foreground">{rotulo}</p>
      {children}
    </div>
  );
}

export function Seletor<T extends string>(props: {
  rotulo: string;
  valor: T;
  opcoes: Record<T, string>;
  aoMudar: (v: T) => void;
}) {
  const chaves = Object.keys(props.opcoes).filter((k): k is T => k in props.opcoes);
  return (
    <div className="space-y-1.5">
      <Label className="text-xs">
        {props.rotulo}
        <select
          value={props.valor}
          onChange={(e) => {
            const v = chaves.find((k) => k === e.target.value);
            if (v !== undefined) props.aoMudar(v);
          }}
          className="mt-1.5 h-8 w-full rounded-lg border border-input bg-card px-3 text-sm font-normal"
        >
          {chaves.map((k) => (
            <option key={k} value={k}>
              {props.opcoes[k]}
            </option>
          ))}
        </select>
      </Label>
    </div>
  );
}
