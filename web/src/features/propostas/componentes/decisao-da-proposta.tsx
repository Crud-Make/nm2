import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useAprovarProposta, useRecusarProposta, type Proposta } from "../api/propostas";
import { textoDaDecisao, textoDoResultado } from "../formatacao";

interface Props {
  proposta: Proposta;
  aoDecidir: (proposta: Proposta) => void;
  aoConflito: () => void;
}

export function DecisaoDaProposta({ proposta, aoDecidir, aoConflito }: Props) {
  const texto = textoDoResultado(proposta);
  if (texto !== undefined) return <Resultado proposta={proposta} texto={texto} />;
  return <Aberta proposta={proposta} aoDecidir={aoDecidir} aoConflito={aoConflito} />;
}

function Resultado({ proposta, texto }: { proposta: Proposta; texto: string }) {
  const decisao = textoDaDecisao(proposta);
  return (
    <div className="space-y-1">
      <p role="status" className="text-sm">
        {texto}
      </p>
      {decisao !== undefined && (
        <p className="text-xs text-muted-foreground tabular-nums">{decisao}</p>
      )}
    </div>
  );
}

function Aberta({ proposta, aoDecidir, aoConflito }: Props) {
  const aprovar = useAprovarProposta();
  const recusar = useRecusarProposta();
  const enviando = proposta.status === "executando" || aprovar.isPending || recusar.isPending;
  const erro = aprovar.error ?? recusar.error;
  const opcoes = callbacks(aoDecidir, aoConflito);
  return (
    <div className="space-y-2">
      {enviando && <p className="text-sm text-muted-foreground">Enviando…</p>}
      {erro !== null && !ehStatus(erro, 409) && <Falha />}
      <div className="flex flex-wrap items-center gap-2">
        <Button
          className="h-8"
          disabled={enviando}
          onClick={() => aprovar.mutate(proposta.id, opcoes)}
        >
          Aprovar
        </Button>
        <Recusa
          id={proposta.id}
          enviando={enviando}
          aoRecusar={(motivo) => recusar.mutate({ id: proposta.id, motivo }, opcoes)}
        />
      </div>
    </div>
  );
}

function Falha() {
  return (
    <p role="alert" className="text-xs text-destructive">
      Não foi possível decidir esta proposta; tente de novo
    </p>
  );
}

function callbacks(aoDecidir: (proposta: Proposta) => void, aoConflito: () => void) {
  return {
    onSuccess: aoDecidir,
    onError: (erro: Error) => {
      if (ehStatus(erro, 409)) aoConflito();
    },
  };
}

function Recusa({
  id,
  enviando,
  aoRecusar,
}: {
  id: string;
  enviando: boolean;
  aoRecusar: (motivo: string) => void;
}) {
  const [aberta, setAberta] = useState(false);
  if (!aberta) return <BotaoRecusar enviando={enviando} aoAbrir={() => setAberta(true)} />;
  return <FormularioDeRecusa id={id} enviando={enviando} aoRecusar={aoRecusar} />;
}

function BotaoRecusar({ enviando, aoAbrir }: { enviando: boolean; aoAbrir: () => void }) {
  return (
    <Button variante="contorno" className="h-8" disabled={enviando} onClick={aoAbrir}>
      Recusar
    </Button>
  );
}

function FormularioDeRecusa({
  id,
  enviando,
  aoRecusar,
}: {
  id: string;
  enviando: boolean;
  aoRecusar: (motivo: string) => void;
}) {
  const [motivo, setMotivo] = useState("");
  return (
    <form
      className="flex flex-wrap items-center gap-2"
      onSubmit={(evento) => {
        evento.preventDefault();
        aoRecusar(motivo.trim());
      }}
    >
      <Input
        name="motivo"
        id={`motivo-${id}`}
        value={motivo}
        maxLength={300}
        placeholder="Motivo, se quiser"
        aria-label="Motivo da recusa"
        onChange={(evento) => setMotivo(evento.target.value)}
        className="h-8 w-56"
      />
      <Button variante="contorno" className="h-8" type="submit" disabled={enviando}>
        Recusar
      </Button>
    </form>
  );
}

export function AlertaDeConflito() {
  return (
    <p role="alert" className="py-2 text-sm text-destructive">
      Outra pessoa já decidiu esta proposta
    </p>
  );
}
