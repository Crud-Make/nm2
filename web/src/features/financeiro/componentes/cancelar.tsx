import { useState } from "react";

import { Button } from "@/ui/button";

import { useCancelarHonorario, useCancelarParcela } from "../api/cancelar";
import { mensagemDoErro } from "../api/honorarios";

const FALHA = "Não foi possível cancelar. Tente de novo.";

type Mutacao = ReturnType<typeof useCancelarHonorario>;

function Abrir({ rotulo, aoAbrir }: { rotulo: string; aoAbrir: () => void }) {
  return (
    <Button variante="fantasma" className="h-7 self-start px-2 text-xs" onClick={aoAbrir}>
      {rotulo}
    </Button>
  );
}

function Confirmar(p: { id: string; rotulo: string; aviso: string; mutacao: Mutacao }) {
  const [confirmando, setConfirmando] = useState(false);
  const [erro, setErro] = useState<string>();
  if (!confirmando) return <Abrir rotulo={p.rotulo} aoAbrir={() => setConfirmando(true)} />;
  const confirmar = () => {
    setErro(undefined);
    p.mutacao.mutate(p.id, {
      onSuccess: () => setConfirmando(false),
      onError: (falha) => setErro(mensagemDoErro(falha, FALHA)),
    });
  };
  return (
    <div className="space-y-2 rounded-lg border p-3">
      <p className="text-sm">{p.aviso}</p>
      <div className="flex gap-2">
        <Button className="h-8" disabled={p.mutacao.isPending} onClick={confirmar}>
          Confirmar cancelamento
        </Button>
        <Button variante="contorno" className="h-8" onClick={() => setConfirmando(false)}>
          Voltar
        </Button>
      </div>
      {erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
    </div>
  );
}

export function CancelarHonorario({ id }: { id: string }) {
  return (
    <Confirmar
      id={id}
      rotulo="Cancelar honorário"
      aviso="As parcelas em aberto são canceladas e saem das contas; as pagas ficam. Nada é apagado."
      mutacao={useCancelarHonorario()}
    />
  );
}

export function CancelarParcela({ id, numero }: { id: string; numero: number }) {
  return (
    <Confirmar
      id={id}
      rotulo={`Cancelar parcela ${numero}`}
      aviso={`A parcela ${numero} sai das contas, sem ser apagada.`}
      mutacao={useCancelarParcela()}
    />
  );
}
