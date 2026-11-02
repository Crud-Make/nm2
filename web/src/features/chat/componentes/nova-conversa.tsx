import type { ReactNode } from "react";

import { useEquipe, type ConversaChat } from "../api/chat";
import { pessoasDaEquipe } from "../pessoas";
import { AbaDireta } from "./direta";

function Fundo(p: { aoFechar: () => void; children: ReactNode }) {
  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
      onClick={(e) => e.currentTarget === e.target && p.aoFechar()}
      onKeyDown={(e) => e.key === "Escape" && p.aoFechar()}
    >
      {p.children}
    </div>
  );
}

function Corpo(p: { euId: string; aoCriar: (c: ConversaChat) => void }) {
  const equipe = useEquipe();
  if (equipe.isError) {
    return (
      <p role="alert" className="text-sm text-destructive">
        Não foi possível carregar a equipe. Feche e abra de novo.
      </p>
    );
  }
  return <AbaDireta pessoas={pessoasDaEquipe(equipe.data, p.euId)} aoCriar={p.aoCriar} />;
}

export function NovaConversa(p: {
  euId: string;
  aoFechar: () => void;
  aoCriar: (c: ConversaChat) => void;
}) {
  return (
    <Fundo aoFechar={p.aoFechar}>
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-nova-conversa"
        className="max-h-[85vh] w-full max-w-lg space-y-3 overflow-y-auto rounded-lg border bg-card p-6 shadow-flutuante"
      >
        <h2 id="titulo-nova-conversa" className="text-lg font-semibold">
          Nova conversa
        </h2>
        <Corpo euId={p.euId} aoCriar={p.aoCriar} />
      </div>
    </Fundo>
  );
}
