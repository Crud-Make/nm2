import { useState, type ReactNode } from "react";

import { AvisoDeFalha } from "@/ui/estado";

import { useEquipe, type ConversaChat } from "../api/chat";
import { pessoasDaEquipe } from "../pessoas";
import { AbaDireta } from "./direta";
import { Formulario } from "./formulario";

type Aba = "direta" | "grupo" | "canal";

const ABAS: [Aba, string][] = [
  ["direta", "Direta"],
  ["grupo", "Grupo"],
  ["canal", "Canal"],
];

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

function Abas(p: { aba: Aba; aoMudar: (aba: Aba) => void }) {
  return (
    <div className="grid grid-cols-3 gap-1">
      {ABAS.map(([id, rotulo]) => (
        <button
          key={id}
          type="button"
          aria-pressed={p.aba === id}
          className={
            p.aba === id
              ? "h-8 rounded-lg bg-primary text-xs font-medium text-primary-foreground"
              : "h-8 rounded-lg bg-muted text-xs font-medium text-muted-foreground"
          }
          onClick={() => p.aoMudar(id)}
        >
          {rotulo}
        </button>
      ))}
    </div>
  );
}

function Corpo(p: {
  aba: Aba;
  euId: string;
  aoCriar: (c: ConversaChat) => void;
  aoFechar: () => void;
}) {
  const equipe = useEquipe();
  if (equipe.isLoadingError) {
    return (
      <p role="alert" className="text-sm text-destructive">
        Não foi possível carregar a equipe. Feche e abra de novo.
      </p>
    );
  }
  if (equipe.isPending) {
    return (
      <p role="status" className="text-sm text-muted-foreground">
        Carregando equipe
      </p>
    );
  }
  const pessoas = pessoasDaEquipe(equipe.data, p.euId);
  if (p.aba === "direta") return <AbaDireta pessoas={pessoas} aoCriar={p.aoCriar} />;
  return (
    <>
      <AvisoDeFalha consulta={equipe} />
      <Formulario
        key={p.aba}
        tipo={p.aba}
        pessoas={pessoas}
        aoCriar={p.aoCriar}
        aoFechar={p.aoFechar}
      />
    </>
  );
}

export function NovaConversa(p: {
  euId: string;
  aoFechar: () => void;
  aoCriar: (c: ConversaChat) => void;
}) {
  const [aba, setAba] = useState<Aba>("direta");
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
        <Abas aba={aba} aoMudar={setAba} />
        <Corpo aba={aba} euId={p.euId} aoCriar={p.aoCriar} aoFechar={p.aoFechar} />
      </div>
    </Fundo>
  );
}
