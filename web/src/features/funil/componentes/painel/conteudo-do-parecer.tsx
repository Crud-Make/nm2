import type { ReactNode } from "react";

import { Button } from "@/ui/button";

import type { Parecer } from "../../api/parecer";
import { MensagemSugerida } from "./mensagem-sugerida";
import type { Template } from "./painel-do-contato";

const QUANDO: Record<Parecer["quandoFalar"], string> = {
  agora: "Falar agora",
  pode_esperar: "Pode esperar",
  nao_cobrar: "Não é hora de cobrar",
};

interface Props {
  parecer: Parecer;
  conversaId?: string;
  template: Template;
  aoMover: (etapaId: string, rotulo: string) => void;
}

export function ConteudoDoParecer({ parecer, conversaId, template, aoMover }: Props) {
  return (
    <div className="space-y-4 p-4 text-sm">
      <p className="text-xs font-medium text-canal-acento">{QUANDO[parecer.quandoFalar]}</p>
      <p>{parecer.resumo}</p>
      <Bloco titulo="Em que pé está">
        <p>{parecer.emQuePe}</p>
      </Bloco>
      <Bloco titulo="O que falta">
        <p>{parecer.oQueFalta}</p>
      </Bloco>
      <Lista titulo="Pontos de atenção" itens={parecer.pontosDeAtencao} />
      {parecer.etapaSugerida !== undefined && (
        <SugestaoDeEtapa etapa={parecer.etapaSugerida} aoMover={aoMover} />
      )}
      <Lista titulo="Dicas" itens={parecer.dicas} />
      <MensagemSugerida
        key={parecer.mensagemSugerida}
        inicial={parecer.mensagemSugerida}
        conversaId={conversaId}
        template={template}
      />
      {parecer.limitacao !== "" && (
        <p className="text-xs text-muted-foreground">{parecer.limitacao}</p>
      )}
    </div>
  );
}

function Bloco({ titulo, children }: { titulo: string; children: ReactNode }) {
  return (
    <section className="space-y-1">
      <h3 className="text-xs font-medium text-muted-foreground">{titulo}</h3>
      {children}
    </section>
  );
}

function Lista({ titulo, itens }: { titulo: string; itens: string[] }) {
  if (itens.length === 0) return null;
  return (
    <Bloco titulo={titulo}>
      <ul className="list-disc space-y-1 pl-4">
        {itens.map((item) => (
          <li key={item}>{item}</li>
        ))}
      </ul>
    </Bloco>
  );
}

type Etapa = NonNullable<Parecer["etapaSugerida"]>;

function SugestaoDeEtapa({ etapa, aoMover }: { etapa: Etapa; aoMover: Props["aoMover"] }) {
  return (
    <Bloco titulo="Sugestão de etapa">
      <div className="space-y-2 border-l-2 border-canal-acento pl-3">
        <p className="font-medium">{etapa.rotulo}</p>
        <p className="text-texto-2">{etapa.porque}</p>
        <Button
          variante="contorno"
          className="h-8"
          onClick={() => aoMover(etapa.etapaId, etapa.rotulo)}
        >
          Mover para {etapa.rotulo}
        </Button>
      </div>
    </Bloco>
  );
}
