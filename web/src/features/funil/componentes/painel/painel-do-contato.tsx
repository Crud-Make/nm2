import { useEffect } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useParecer } from "../../api/parecer";
import { ConteudoDoParecer } from "./conteudo-do-parecer";
import type { Ligacoes, Template } from "./template";

export interface ContatoDoPainel {
  contatoId: string;
  nome: string;
  telefone: string;
  etapaRotulo: string;
}

interface Props {
  contato: ContatoDoPainel;
  template: Template;
  ligacoes: Ligacoes;
  aoFechar: () => void;
  aoMover: (etapaId: string, rotulo: string) => void;
}

export function PainelDoContato({
  contato,
  template,
  ligacoes: HistoricoDeLigacoes,
  aoFechar,
  aoMover,
}: Props) {
  useEffect(() => {
    const aoTeclar = (evento: KeyboardEvent) => {
      if (evento.key === "Escape") aoFechar();
    };
    window.addEventListener("keydown", aoTeclar);
    return () => window.removeEventListener("keydown", aoTeclar);
  }, [aoFechar]);
  const nome = contato.nome !== "" ? contato.nome : contato.telefone;
  return (
    <aside
      role="dialog"
      aria-label={`Painel de ${nome}`}
      className="fixed inset-y-0 right-0 z-30 flex w-full max-w-md flex-col border-l bg-card shadow-flutuante"
    >
      <header className="flex items-start gap-3 border-b px-4 py-3">
        <div className="min-w-0 flex-1">
          <h2 className="truncate text-sm font-medium">{nome}</h2>
          <p className="text-xs text-muted-foreground tabular-nums">{contato.telefone}</p>
          <p className="mt-1 text-xs text-texto-2">{contato.etapaRotulo}</p>
        </div>
        <Button variante="fantasma" className="h-8 px-2" onClick={aoFechar}>
          Fechar
        </Button>
      </header>
      <div className="min-h-0 flex-1 overflow-y-auto">
        <Corpo contatoId={contato.contatoId} template={template} aoMover={aoMover} />
        <div className="border-t p-4">
          <HistoricoDeLigacoes contatoId={contato.contatoId} />
        </div>
      </div>
    </aside>
  );
}

function Corpo({
  contatoId,
  template,
  aoMover,
}: Pick<Props, "aoMover" | "template"> & { contatoId: string }) {
  const consulta = useParecer(contatoId);
  if (consulta.isFetching && consulta.data?.estado !== "pronto") return <Lendo />;
  if (consulta.isError) {
    return (
      <EstadoErro
        mensagem="Não consegui montar o parecer: a conexão falhou."
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  const dado = consulta.data;
  if (dado === undefined) return <Lendo />;
  if (dado.estado === "sem_conversa") return <SemConversa />;

  if (dado.estado === "sem_parecer" || dado.parecer === undefined) {
    return (
      <EstadoErro
        mensagem={`Não consegui montar o parecer${dado.motivo ? `: ${dado.motivo}` : "."}`}
        aoTentar={() => void consulta.refetch()}
      />
    );
  }
  return (
    <ConteudoDoParecer
      parecer={dado.parecer}
      conversaId={dado.conversaId}
      template={template}
      aoMover={aoMover}
    />
  );
}

function Lendo() {
  return (
    <Carregando rotulo="Lendo a conversa">
      <div className="space-y-3 p-4">
        <p className="text-sm text-muted-foreground">Lendo a conversa</p>
        <Esqueleto className="h-12 w-full" />
        <Esqueleto className="h-4 w-2/3" />
        <Esqueleto className="h-4 w-1/2" />
        <Esqueleto className="h-20 w-full" />
      </div>
    </Carregando>
  );
}

function SemConversa() {
  return (
    <EstadoVazio titulo="Não há conversa para ler">
      Este contato ainda não mandou mensagem.
    </EstadoVazio>
  );
}
