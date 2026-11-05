import type { ReactNode } from "react";

// diálogo simples da feature: fundo escuro, Esc e clique fora fecham
export function Janela(p: {
  titulo: string;
  idTitulo: string;
  largura: string;
  aoFechar: () => void;
  aviso?: string;
  children: ReactNode;
}) {
  return (
    <div
      className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4"
      onClick={p.aoFechar}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby={p.idTitulo}
        onClick={(e) => e.stopPropagation()}
        onKeyDown={(e) => e.key === "Escape" && p.aoFechar()}
        className={`flex max-h-full w-full flex-col gap-4 overflow-y-auto rounded-lg border bg-background p-4 ${p.largura}`}
      >
        <header>
          <h2 id={p.idTitulo} className="text-base font-semibold">
            {p.titulo}
          </h2>
          {p.aviso !== undefined && <p className="text-xs text-muted-foreground">{p.aviso}</p>}
        </header>
        {p.children}
      </div>
    </div>
  );
}

export function Escolha<T extends string>(p: {
  rotulo: string;
  valor: T;
  opcoes: readonly { valor: T; rotulo: string }[];
  aoMudar: (v: T) => void;
  desligada?: boolean;
  className?: string;
}) {
  return (
    <label className="flex flex-col gap-1 text-xs">
      {p.rotulo}
      <select
        className={`rounded-lg border border-input bg-card px-2 text-sm ${p.className ?? "h-10"}`}
        disabled={p.desligada}
        value={p.valor}
        onChange={(e) => {
          const achada = p.opcoes.find((o) => o.valor === e.target.value);
          if (achada !== undefined) p.aoMudar(achada.valor);
        }}
      >
        {p.opcoes.map((o) => (
          <option key={o.valor} value={o.valor}>
            {o.rotulo}
          </option>
        ))}
      </select>
    </label>
  );
}
