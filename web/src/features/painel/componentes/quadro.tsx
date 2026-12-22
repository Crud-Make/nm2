import type { ReactNode } from "react";

import "./quadro.css";

// coluna do painel jurídico: cabeçalho, corpo e rodapé na mesma medida dos dois lados (spec 095)
export function Quadro(p: {
  titulo: string;
  detalhe?: ReactNode;
  acao?: ReactNode;
  rodape?: ReactNode;
  children: ReactNode;
}) {
  return (
    <section
      aria-label={p.titulo}
      className="flex h-full min-w-0 flex-col rounded-xl border bg-card"
    >
      <header className="flex min-h-[68px] items-center gap-3 border-b px-5 py-3">
        <div className="min-w-0 flex-1">
          <h2 className="coluna-titulo text-base leading-tight font-semibold">{p.titulo}</h2>
          {p.detalhe !== undefined && (
            <p className="mt-1 text-xs text-muted-foreground tabular-nums">{p.detalhe}</p>
          )}
        </div>
        {p.acao}
      </header>
      <div className="flex-1 px-5 py-4">{p.children}</div>
      {p.rodape !== undefined && (
        <footer className="flex min-h-[52px] items-center border-t px-5 py-2.5">{p.rodape}</footer>
      )}
    </section>
  );
}

export function Grupo(p: { titulo: string; contagem?: number; children: ReactNode }) {
  return (
    <div className="space-y-1.5">
      <h3 className="flex items-center justify-between text-[11px] font-semibold tracking-wide text-muted-foreground uppercase">
        <span>{p.titulo}</span>
        {p.contagem !== undefined && <span className="tabular-nums">{p.contagem}</span>}
      </h3>
      {p.children}
    </div>
  );
}

export const VAZIO = "text-sm text-muted-foreground";
