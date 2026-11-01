import type { ReactNode } from "react";

import type { Pasta } from "../api/pasta";
import { estiloDoStatus } from "../estilos";

export const AINDA_NAO = "Ainda não disponível nesta versão";

// layout do NM ONE (ClientePastaPage.tsx:233-300); o que vem das abas da parte E fica vazio, sem inventar (cenário 22)
export function Visao360({ pasta }: { pasta: Pasta }) {
  return (
    <div className="grid gap-6 lg:grid-cols-3">
      <div className="space-y-6 lg:col-span-2">
        <Bloco titulo="Resumo Inteligente">
          A próxima providência aparece aqui quando a documentação e as tarefas da pasta chegarem.
        </Bloco>
        <Bloco titulo="Histórico recente">{AINDA_NAO}</Bloco>
      </div>
      <div className="space-y-6">
        <section aria-labelledby="situacao" className="space-y-2">
          <h2 id="situacao" className="text-sm font-semibold">
            Situação atual
          </h2>
          <dl className="space-y-1.5 text-sm">
            <Par rotulo="Status">{estiloDoStatus(pasta.status).rotulo}</Par>
            <Par rotulo="Advogado">{pasta.advogado?.nome ?? "—"}</Par>
            <Par rotulo="Estagiário">{pasta.estagiario?.nome ?? "—"}</Par>
          </dl>
        </section>
        <Bloco titulo="Próximos compromissos">{AINDA_NAO}</Bloco>
      </div>
    </div>
  );
}

function Bloco({ titulo, children }: { titulo: string; children: ReactNode }) {
  return (
    <section className="space-y-2">
      <h2 className="text-sm font-semibold">{titulo}</h2>
      <p className="text-sm text-muted-foreground">{children}</p>
    </section>
  );
}

function Par({ rotulo, children }: { rotulo: string; children: ReactNode }) {
  return (
    <div className="flex justify-between gap-2">
      <dt className="text-muted-foreground">{rotulo}</dt>
      <dd className="text-right font-medium">{children}</dd>
    </div>
  );
}
