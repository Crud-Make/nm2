import { useState } from "react";

import { PainelConteudo } from "./painel-conteudo";

const ABAS = [
  { id: "origem", rotulo: "De onde vêm" },
  { id: "indicacoes", rotulo: "Indicações" },
  { id: "conteudo", rotulo: "Conteúdo" },
] as const;

type Aba = (typeof ABAS)[number]["id"];

function Abas(p: { ativa: Aba; aoEscolher: (aba: Aba) => void }) {
  return (
    <div role="tablist" className="flex flex-wrap gap-1 border-b">
      {ABAS.map((aba) => (
        <button
          key={aba.id}
          type="button"
          role="tab"
          aria-selected={p.ativa === aba.id}
          onClick={() => p.aoEscolher(aba.id)}
          className="-mb-px border-b-2 border-transparent px-3 py-2 text-sm text-muted-foreground hover:text-foreground aria-selected:border-canal-acento aria-selected:font-medium aria-selected:text-foreground"
        >
          {aba.rotulo}
        </button>
      ))}
    </div>
  );
}

function AbaIndisponivel({ titulo }: { titulo: string }) {
  return (
    <div className="rounded-lg border border-dashed p-6">
      <p className="text-sm font-medium">{titulo}</p>
      <p className="mt-1 text-sm text-muted-foreground">Ainda não disponível.</p>
    </div>
  );
}

function AvisoDaEtica() {
  return (
    <div className="rounded-lg border bg-card p-4">
      <p className="text-sm font-medium">Por que não existe campo de preço aqui</p>
      <p className="mt-1.5 text-xs text-muted-foreground">
        A publicidade da advocacia segue o Código de Ética da OAB, que trata conteúdo informativo de
        forma diferente de oferta comercial. Este módulo foi feito só para o primeiro caso — por
        isso não tem campo de valor, promoção nem resultado prometido.
      </p>
      <p className="mt-1.5 text-xs text-muted-foreground">
        <span className="text-foreground">A régua é sua, não do sistema.</span> Cada publicação
        passa por uma conferência antes de constar como publicada, e fica gravado quem conferiu e
        quando.
      </p>
    </div>
  );
}

export function TelaDeMarketing(p: { euId: string; admin: boolean }) {
  const [aba, setAba] = useState<Aba>("conteudo");
  const titulo = aba === "origem" ? "De onde vêm" : "Indicações";
  return (
    <main className="min-w-0 space-y-4 p-4">
      <h1 className="text-lg font-semibold">Marketing e Vendas</h1>
      <Abas ativa={aba} aoEscolher={setAba} />
      <div role="tabpanel" className="space-y-4">
        {aba === "conteudo" ? (
          <>
            <PainelConteudo euId={p.euId} admin={p.admin} />
            <AvisoDaEtica />
          </>
        ) : (
          <AbaIndisponivel titulo={titulo} />
        )}
      </div>
    </main>
  );
}
