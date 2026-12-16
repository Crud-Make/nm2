import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Carregando, Esqueleto } from "@/ui/estado";

import {
  useAceitarProposta,
  useProposta,
  useRecusarProposta,
  type PropostaAgente,
} from "../../api/agente";
import { prazoLegivel, textoDoErro } from "../../formatacao";
import {
  corpoDoAceite,
  faltaAlgo,
  rotuloDaPrioridade,
  type Completado,
  type Faltando,
} from "../../proposta";
import { CamposDaProposta } from "./campos-da-proposta";
import { CartaoDaAcao } from "./cartao-da-acao";

function Linha(p: { rotulo: string; valor: string | undefined }) {
  if (p.valor === undefined) return null;
  return (
    <div className="flex gap-2">
      <dt className="w-24 shrink-0 text-muted-foreground">{p.rotulo}</dt>
      <dd className="min-w-0 break-words">{p.valor}</dd>
    </div>
  );
}

function Rascunho({ r }: { r: PropostaAgente["rascunho"] }) {
  return (
    <dl className="space-y-1 text-xs">
      <Linha
        rotulo="Descrição"
        valor={r.descricao === "" ? undefined : r.descricao}
      />
      <Linha rotulo="Responsável" valor={r.responsavel?.nome} />
      <Linha
        rotulo="Prazo"
        valor={
          r.prazo === undefined
            ? undefined
            : prazoLegivel(r.prazo, r.prazoComHora === true)
        }
      />
      <Linha rotulo="Prioridade" valor={rotuloDaPrioridade(r.prioridade)} />
    </dl>
  );
}

export function mensagemDoErro(erro: unknown): string {
  if (ehStatus(erro, 409)) return "Esta proposta já foi decidida ou expirou.";
  if (ehStatus(erro, 422)) {
    return textoDoErro(
      erro,
      "A tarefa não foi aceita. Confira o responsável e o prazo.",
    );
  }
  return "Não foi possível concluir agora. Tente de novo.";
}

function Decidida({ proposta }: { proposta: PropostaAgente }) {
  if (proposta.status === "aceita") {
    return (
      <p className="mt-2 flex items-center justify-between gap-2 border-t pt-2 text-xs">
        <span className="font-medium">Tarefa criada</span>
        {proposta.tarefaId !== undefined && (
          <a
            className="text-primary underline"
            href={`/tarefas?aberto=${proposta.tarefaId}`}
          >
            Abrir tarefa
          </a>
        )}
      </p>
    );
  }
  const texto = proposta.status === "recusada" ? "Descartada" : "Expirou";
  return (
    <p className="mt-2 border-t pt-2 text-xs text-muted-foreground">{texto}</p>
  );
}

function Aberta(p: {
  proposta: PropostaAgente;
  conversaId: string;
  aoCorrigir: () => void;
}) {
  const { proposta } = p;
  const [completado, setCompletado] = useState<Completado>({});
  const aceitar = useAceitarProposta(proposta.id, p.conversaId);
  const recusar = useRecusarProposta(proposta.id, p.conversaId);
  const ocupado = aceitar.isPending || recusar.isPending;
  const erro = aceitar.error ?? recusar.error;
  const mudar = (campo: Faltando, valor: string) =>
    setCompletado((c) => ({ ...c, [campo]: valor }));
  return (
    <>
      <CamposDaProposta
        faltando={proposta.faltando}
        completado={completado}
        aoMudar={mudar}
      />
      {erro !== null && (
        <p role="alert" className="mt-2 text-xs text-destructive">
          {mensagemDoErro(erro)}
        </p>
      )}
      <div className="mt-2 flex gap-2">
        <Button
          className="h-8 text-xs"
          disabled={ocupado || faltaAlgo(proposta.faltando, completado)}
          onClick={() =>
            aceitar.mutate(corpoDoAceite(proposta.faltando, completado))
          }
        >
          {aceitar.isPending ? "Criando..." : "Criar"}
        </Button>
        <Button
          variante="contorno"
          className="h-8 text-xs"
          disabled={ocupado}
          onClick={() => recusar.mutate(undefined, { onSuccess: p.aoCorrigir })}
        >
          Corrigir
        </Button>
      </div>
    </>
  );
}

function Corpo(p: { id: string; conversaId: string; aoCorrigir: () => void }) {
  const q = useProposta(p.id);
  if (q.isPending) {
    return (
      <Carregando rotulo="Carregando a proposta">
        <Esqueleto className="h-16" />
      </Carregando>
    );
  }
  if (q.isError) {
    const texto = ehStatus(q.error, 404)
      ? "Esta proposta não está mais disponível."
      : "Não foi possível carregar a proposta.";
    return (
      <p role="alert" className="text-xs text-destructive">
        {texto}{" "}
        <button
          type="button"
          className="underline"
          onClick={() => void q.refetch()}
        >
          Tentar de novo
        </button>
      </p>
    );
  }
  if (q.data.tipo !== "tarefa.criar") {
    return (
      <>
        <p className="mb-2 text-xs font-semibold">Confirmar ação</p>
        <CartaoDaAcao proposta={q.data} conversaId={p.conversaId} />
      </>
    );
  }
  return (
    <Tarefa
      proposta={q.data}
      conversaId={p.conversaId}
      aoCorrigir={p.aoCorrigir}
    />
  );
}

function Tarefa(p: {
  proposta: PropostaAgente;
  conversaId: string;
  aoCorrigir: () => void;
}) {
  return (
    <>
      <p className="mb-2 text-xs font-semibold">Nova tarefa</p>
      <Rascunho r={p.proposta.rascunho} />
      {p.proposta.status === "aberta" ? (
        <Aberta {...p} />
      ) : (
        <Decidida proposta={p.proposta} />
      )}
    </>
  );
}

export function CartaoDaProposta(p: {
  id: string;
  conversaId: string;
  aoCorrigir: () => void;
}) {
  return (
    <section
      aria-label="Proposta do agente"
      className="mt-2 w-72 max-w-full rounded-md border bg-card p-3 text-foreground"
    >
      <Corpo {...p} />
    </section>
  );
}
