import { Button } from "@/ui/button";

import type { Alteracao } from "../api/alteracoes";
import type { Decisoes } from "./use-chat-do-documento";

const SITUACAO: Record<Exclude<Alteracao["estado"], "pendente">, string> = {
  aceita: "Aceita",
  recusada: "Recusada",
  vencida: "Vencida: a minuta mudou antes da decisão",
};

function Trecho({ alteracao }: { alteracao: Alteracao }) {
  return (
    <p className="max-h-40 overflow-y-auto text-sm whitespace-pre-wrap">
      {alteracao.antes !== "" && (
        <del className="alteracao-removida">{alteracao.antes}</del>
      )}
      {alteracao.antes !== "" && alteracao.depois !== "" && " "}
      {alteracao.depois !== "" && (
        <ins className="alteracao-inserida">{alteracao.depois}</ins>
      )}
    </p>
  );
}

export function AlteracaoProposta(p: {
  alteracao: Alteracao;
  decisoes: Decisoes;
  podeAceitar: boolean;
}) {
  const { alteracao, decisoes } = p;
  const onde =
    alteracao.paragrafo === undefined
      ? ""
      : ` · parágrafo ${alteracao.paragrafo}`;
  return (
    <li className="space-y-1.5 border-t border-border pt-2">
      <p className="text-xs text-muted-foreground tabular-nums">
        Alteração{onde}
        {alteracao.estado !== "pendente" && ` · ${SITUACAO[alteracao.estado]}`}
      </p>
      <Trecho alteracao={alteracao} />
      {alteracao.estado === "pendente" && (
        <div className="flex gap-2">
          <Button
            className="h-7"
            disabled={!p.podeAceitar || decisoes.ocupado}
            onClick={() => decisoes.decidir(alteracao.id, "aceitar")}
          >
            Aceitar
          </Button>
          <Button
            variante="contorno"
            className="h-7"
            disabled={decisoes.ocupado}
            onClick={() => decisoes.decidir(alteracao.id, "recusar")}
          >
            Recusar
          </Button>
        </div>
      )}
    </li>
  );
}

function BotoesDeTodas({
  decisoes,
  podeAceitar,
}: {
  decisoes: Decisoes;
  podeAceitar: boolean;
}) {
  return (
    <div className="flex gap-2">
      <Button
        className="h-7"
        disabled={!podeAceitar || decisoes.ocupado}
        onClick={() => decisoes.decidirTodas("aceitar")}
      >
        Aceitar todas
      </Button>
      <Button
        variante="contorno"
        className="h-7"
        disabled={decisoes.ocupado}
        onClick={() => decisoes.decidirTodas("recusar")}
      >
        Recusar todas
      </Button>
    </div>
  );
}

// "Aceitar todas" grava uma versão só; sem texto não salvo para não perder o que a pessoa digitou
export function DecidirTodas(p: {
  pendentes: number;
  decisoes: Decisoes;
  podeAceitar: boolean;
}) {
  const { pendentes, decisoes } = p;
  if (pendentes === 0 && decisoes.aviso === null) return null;
  return (
    <div className="space-y-2 border-b border-border pb-3" aria-live="polite">
      {pendentes > 0 && (
        <div className="flex flex-wrap items-center justify-between gap-2">
          <p className="text-sm tabular-nums">
            {pendentes === 1
              ? "1 alteração pendente"
              : `${pendentes} alterações pendentes`}
          </p>
          <BotoesDeTodas decisoes={decisoes} podeAceitar={p.podeAceitar} />
        </div>
      )}
      {pendentes > 0 && !p.podeAceitar && (
        <p className="text-xs text-atencao">
          Salve a minuta antes de aceitar: o texto não salvo se perderia.
        </p>
      )}
      {decisoes.aviso !== null && (
        <p role="alert" className="text-xs text-destructive">
          {decisoes.aviso}
        </p>
      )}
    </div>
  );
}
