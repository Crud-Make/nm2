import { useEffect, useState } from "react";

import { Button } from "@/ui/button";
import { AvisoDeFalha, Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";

import { useParecer } from "../../api/parecer";
import { ConteudoDoParecer } from "./conteudo-do-parecer";
import {
  AbaArquivos,
  AbaDados,
  AbaLinhaDoTempo,
  AbaTarefas,
  QualificacaoBant,
} from "./abas-da-ficha";
import type { Ligacoes, Reunioes, Template } from "./template";

export interface ContatoDoPainel {
  contatoId: string;
  nome: string;
  telefone: string;
  etapaRotulo: string;
  conversaId?: string;
  etapaDesde?: string;
  responsavel?: { nome: string };
  perdidoEm?: string;
  motivoTexto?: string;
}

const ABAS = [
  ["analise", "Análise"],
  ["dados", "Dados"],
  ["linha", "Linha do tempo"],
  ["ligacoes", "Ligações"],
  ["reunioes", "Reuniões"],
  ["tarefas", "Tarefas e agenda"],
  ["arquivos", "Arquivos"],
] as const;
type Aba = (typeof ABAS)[number][0];

interface Props {
  contato: ContatoDoPainel;
  template: Template;
  ligacoes: Ligacoes;
  reunioes: Reunioes;
  aoFechar: () => void;
  aoMover: (etapaId: string, rotulo: string) => void;
}

export function PainelDoContato({
  contato,
  template,
  ligacoes: HistoricoDeLigacoes,
  reunioes: ReunioesDeVenda,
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
  const [aba, setAba] = useState<Aba>("analise");
  const nome = contato.nome !== "" ? contato.nome : contato.telefone;
  return (
    <aside
      role="dialog"
      aria-label={`Ficha de ${nome}`}
      className="fixed inset-y-0 right-0 z-30 flex w-full max-w-2xl flex-col border-l bg-card shadow-flutuante"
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
      <div
        role="tablist"
        aria-label="Abas da ficha"
        className="flex gap-1 overflow-x-auto border-b px-2"
      >
        {ABAS.map(([chave, rotulo]) => (
          <button
            key={chave}
            type="button"
            role="tab"
            aria-selected={aba === chave}
            onClick={() => setAba(chave)}
            className="-mb-px shrink-0 border-b-2 border-transparent px-2.5 py-2 text-sm text-muted-foreground hover:text-foreground aria-selected:border-foreground aria-selected:font-medium aria-selected:text-foreground"
          >
            {rotulo}
          </button>
        ))}
      </div>
      <div role="tabpanel" className="min-h-0 flex-1 overflow-y-auto">
        {aba === "analise" && (
          <>
            <Corpo contatoId={contato.contatoId} template={template} aoMover={aoMover} />
            <QualificacaoBant contatoId={contato.contatoId} />
          </>
        )}
        {aba === "dados" && <AbaDados contato={contato} />}
        {aba === "linha" && <AbaLinhaDoTempo contato={contato} />}
        {aba === "ligacoes" && (
          <div className="p-4">
            <HistoricoDeLigacoes contatoId={contato.contatoId} />
          </div>
        )}
        {aba === "reunioes" && (
          <div className="p-4">
            <ReunioesDeVenda contatoId={contato.contatoId} />
          </div>
        )}
        {aba === "tarefas" && <AbaTarefas contatoId={contato.contatoId} />}
        {aba === "arquivos" && <AbaArquivos conversaId={contato.conversaId} />}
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
  if (consulta.isLoadingError) {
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
    <>
      <AvisoDeFalha consulta={consulta} />
      <ConteudoDoParecer
        parecer={dado.parecer}
        conversaId={dado.conversaId}
        template={template}
        aoMover={aoMover}
      />
    </>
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
