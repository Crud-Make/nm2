import { useState, type ComponentType } from "react";

import { Button } from "@/ui/button";

import { PainelConteudo } from "./painel-conteudo";
import { PainelIndicacoes } from "./painel-indicacoes";
import { PainelOrigem } from "./painel-origem";
import { RegistrarIndicacao } from "./registrar-indicacao";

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
          className="-mb-px border-b-2 border-transparent px-3 py-1.5 text-[13px] text-muted-foreground hover:text-foreground aria-selected:border-canal-acento aria-selected:font-medium aria-selected:text-foreground"
        >
          {aba.rotulo}
        </button>
      ))}
    </div>
  );
}

function AvisoDaEtica() {
  return (
    <div className="rounded-md border bg-card p-3">
      <p className="text-sm font-medium">Por que não existe campo de preço aqui</p>
      <p className="mt-1 text-xs text-muted-foreground">
        A publicidade da advocacia segue o Código de Ética da OAB, que trata conteúdo informativo de
        forma diferente de oferta comercial. Este módulo foi feito só para o primeiro caso — por
        isso não tem campo de valor, promoção nem resultado prometido.
      </p>
      <p className="mt-1 text-xs text-muted-foreground">
        <span className="text-foreground">A régua é sua, não do sistema.</span> Cada publicação
        passa por uma conferência antes de constar como publicada, e fica gravado quem conferiu e
        quando.
      </p>
    </div>
  );
}

// quem monta a tela entrega o painel do contato da 036 (spec 037-C)
export type PainelDoContato = ComponentType<{ contatoId: string; aoFechar: () => void }>;

export function TelaDeMarketing(p: { euId: string; admin: boolean; painel?: PainelDoContato }) {
  const [aba, setAba] = useState<Aba>("conteudo");
  const [registrando, setRegistrando] = useState(false);
  const [contato, setContato] = useState<string | null>(null);
  const Painel = p.painel;
  return (
    <main className="min-w-0 space-y-3 px-4 py-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h1 className="text-xl font-semibold">Marketing e Vendas</h1>
        {aba !== "conteudo" && (
          <Button className="h-8 text-[13px]" onClick={() => setRegistrando(true)}>
            Registrar indicação
          </Button>
        )}
      </div>
      <Abas ativa={aba} aoEscolher={setAba} />
      <div role="tabpanel" className="space-y-3">
        {aba === "conteudo" ? (
          <>
            <PainelConteudo euId={p.euId} admin={p.admin} />
            <AvisoDaEtica />
          </>
        ) : aba === "origem" ? (
          <PainelOrigem
            aoRegistrar={() => setRegistrando(true)}
            aoAbrirContato={Painel === undefined ? undefined : setContato}
          />
        ) : (
          <PainelIndicacoes aoAbrirContato={Painel === undefined ? undefined : setContato} />
        )}
      </div>
      {Painel !== undefined && contato !== null && (
        <Painel contatoId={contato} aoFechar={() => setContato(null)} />
      )}
      {registrando && <RegistrarIndicacao aoFechar={() => setRegistrando(false)} />}
    </main>
  );
}
