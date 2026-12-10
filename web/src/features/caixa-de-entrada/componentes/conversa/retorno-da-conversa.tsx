import { useId, useState, type FormEvent } from "react";

import type { components } from "@/api/esquema";
import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useCancelarRetorno, useRetorno } from "../../api/retorno";
import { dataEHoraDoEscritorio } from "../../formatacao";

type Retorno = components["schemas"]["Retorno"];

const FAIXA =
  "flex min-h-10 shrink-0 flex-wrap items-center gap-x-3 gap-y-1 px-3 py-2 text-sm md:px-5";
const LINK =
  "shrink-0 font-medium text-canal-acento-texto underline-offset-2 hover:underline focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";
const LIMITE_DO_MOTIVO = 500;

// o retorno que o agente combinou com o cliente; a equipe só confere e, se preciso, cancela (spec 028, cenários 1 e 12)
export function RetornoDaConversa({ conversaId }: { conversaId: string }) {
  const consulta = useRetorno(conversaId);
  // carregando e sem retorno não ocupam a faixa: a maioria das conversas não tem retorno
  if (consulta.isPending) {
    return (
      <p role="status" className="sr-only">
        Lendo o retorno agendado
      </p>
    );
  }
  if (consulta.isError) {
    return (
      <div role="alert" className={`${FAIXA} border-b bg-card`}>
        <span className="text-muted-foreground">
          Não foi possível ler o retorno agendado.
        </span>
        <button
          type="button"
          onClick={() => void consulta.refetch()}
          className={LINK}
        >
          Tentar de novo
        </button>
      </div>
    );
  }
  if (consulta.data === null) return null;
  return <RetornoAgendado conversaId={conversaId} retorno={consulta.data} />;
}

function quemAgendou(agendadoPor: string): string {
  return agendadoPor === "agente"
    ? "agendado pelo agente"
    : `agendado por ${agendadoPor}`;
}

function RetornoAgendado({
  conversaId,
  retorno,
}: {
  conversaId: string;
  retorno: Retorno;
}) {
  const [cancelando, setCancelando] = useState(false);
  return (
    <section
      aria-label="Retorno agendado"
      className="shrink-0 border-b bg-card"
    >
      <div className={FAIXA}>
        <p className="min-w-0 flex-1">
          <span className="font-medium tabular-nums">
            Retorno agendado para {dataEHoraDoEscritorio(retorno.paraQuando)}
          </span>
          {` — ${retorno.motivo}`}
          <span className="block text-xs text-muted-foreground">
            {quemAgendou(retorno.agendadoPor)}
          </span>
        </p>
        {!cancelando && (
          <Button
            variante="contorno"
            className="h-8"
            onClick={() => setCancelando(true)}
          >
            Cancelar retorno
          </Button>
        )}
      </div>
      {cancelando && (
        <CancelarRetorno
          conversaId={conversaId}
          aoDesistir={() => setCancelando(false)}
        />
      )}
    </section>
  );
}

function mensagemDoErro(erro: unknown): string {
  return ehStatus(erro, 404)
    ? "Este retorno já saiu ou foi cancelado."
    : "Não foi possível cancelar o retorno. Tente de novo.";
}

function CancelarRetorno({
  conversaId,
  aoDesistir,
}: {
  conversaId: string;
  aoDesistir: () => void;
}) {
  const [motivo, setMotivo] = useState("");
  const cancelar = useCancelarRetorno(conversaId);
  const limpo = motivo.trim();
  const enviar = (evento: FormEvent) => {
    evento.preventDefault();
    if (limpo !== "") cancelar.mutate(limpo);
  };
  return (
    <form
      onSubmit={enviar}
      className="flex flex-wrap items-end gap-2 px-3 pb-3 md:px-5"
    >
      <CampoDoMotivo
        motivo={motivo}
        aoMudar={setMotivo}
        erro={cancelar.isError ? mensagemDoErro(cancelar.error) : undefined}
      />
      <Button type="submit" disabled={limpo === "" || cancelar.isPending}>
        {cancelar.isPending ? "Cancelando…" : "Confirmar cancelamento"}
      </Button>
      <Button
        variante="fantasma"
        disabled={cancelar.isPending}
        onClick={aoDesistir}
      >
        Manter retorno
      </Button>
    </form>
  );
}

interface CampoProps {
  motivo: string;
  aoMudar: (motivo: string) => void;
  erro: string | undefined;
}

function CampoDoMotivo({ motivo, aoMudar, erro }: CampoProps) {
  const idDoCampo = useId();
  return (
    <div className="min-w-56 flex-1 space-y-1">
      <label htmlFor={idDoCampo} className="text-xs font-medium text-texto-2">
        Por que cancelar
      </label>
      <Input
        id={idDoCampo}
        value={motivo}
        maxLength={LIMITE_DO_MOTIVO}
        autoFocus
        aria-invalid={erro !== undefined}
        onChange={(evento) => aoMudar(evento.target.value)}
        className="h-9"
      />
      {erro !== undefined && (
        <p role="alert" className="text-xs text-destructive">
          {erro}
        </p>
      )}
    </div>
  );
}
