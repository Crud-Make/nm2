import { useEffect, useRef } from "react";

import type { Fala } from "../../api/voz-ao-vivo";

export type Linha = Fala & { cortada?: boolean };

const QUEM: Record<Fala["papel"], string> = { caco: "Caco", usuario: "Você" };

// a fala atual em destaque, as anteriores esmaecidas; o fim da lista fica sempre à vista
export function Legendas({
  linhas,
  atual,
  ouvindo,
}: {
  linhas: Linha[];
  atual: string;
  ouvindo: boolean;
}) {
  const fim = useRef<HTMLDivElement>(null);
  useEffect(() => {
    // scrollIntoView devolve Promise no Chrome novo; o efeito não pode retornar isso como limpeza
    fim.current?.scrollIntoView({ behavior: "smooth", block: "end" });
  });
  const emDestaque = atual ? -1 : linhas.length - 1;
  return (
    <div
      aria-live="polite"
      className="flex max-h-60 w-full max-w-2xl flex-col gap-3 overflow-y-auto text-left"
    >
      {linhas.map((l, i) => (
        <p key={i} className={i === emDestaque ? "text-lg" : "text-base text-muted-foreground"}>
          <span className="mr-2 text-sm font-medium text-muted-foreground">{QUEM[l.papel]}</span>
          {l.texto}
        </p>
      ))}
      {atual && (
        <p className="text-lg">
          <span className="mr-2 text-sm font-medium text-muted-foreground">Caco</span>
          {atual}
        </p>
      )}
      {ouvindo && <p className="text-sm text-muted-foreground">ouvindo…</p>}
      <div ref={fim} />
    </div>
  );
}
