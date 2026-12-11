import { useState } from "react";

import { Button } from "@/ui/button";

import { textoDoErro, useMarcarPerdido, type MotivoPerda } from "../api/funil";
import { MOTIVOS } from "../regras";

interface Props {
  contatoId: string;
  nome: string;
  aoFechar: () => void;
  aoMarcar: (texto: string) => void;
}

const LISTA = Object.entries(MOTIVOS) as [MotivoPerda, string][];

// cancelar só fecha: o cartão nunca saiu da coluna, o quadro só muda depois do servidor (spec 061, item 2)
export function PedidoDeMotivo(p: Props) {
  const [motivo, setMotivo] = useState<MotivoPerda | null>(null);
  const [texto, setTexto] = useState("");
  const marcar = useMarcarPerdido();
  const outro = motivo === "outro";
  const pronto = motivo !== null && (!outro || texto.trim() !== "");
  const confirmar = () => {
    if (motivo === null) return;
    const pedido = { contatoId: p.contatoId, motivo, texto: outro ? texto.trim() : undefined };
    marcar.mutate(pedido, { onSuccess: () => p.aoMarcar(`${p.nome} marcado como perdido`) });
  };
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-perda"
        className="w-full max-w-sm space-y-3 rounded-xl border bg-card p-5 shadow-flutuante"
      >
        <h2 id="titulo-perda" className="font-semibold">
          Por que {p.nome} foi perdido?
        </h2>
        <Motivos motivo={motivo} aoEscolher={setMotivo} />
        {outro && <TextoDoOutro texto={texto} aoMudar={setTexto} />}
        {marcar.isError && (
          <p role="alert" className="text-sm text-destructive">
            {textoDoErro("marcar", marcar.error)}
          </p>
        )}
        <div className="flex justify-end gap-2 pt-2">
          <Button variante="contorno" onClick={p.aoFechar}>
            Cancelar
          </Button>
          <Button onClick={confirmar} disabled={!pronto || marcar.isPending}>
            Marcar como perdido
          </Button>
        </div>
      </div>
    </div>
  );
}

function Motivos(p: { motivo: MotivoPerda | null; aoEscolher: (m: MotivoPerda) => void }) {
  return (
    <fieldset className="grid gap-0.5">
      <legend className="sr-only">Motivo da perda</legend>
      {LISTA.map(([chave, rotulo]) => (
        <label
          key={chave}
          className="flex items-center gap-2 rounded px-2 py-1 text-sm hover:bg-pairar"
        >
          <input
            type="radio"
            name="motivo"
            checked={p.motivo === chave}
            onChange={() => p.aoEscolher(chave)}
          />
          {rotulo}
        </label>
      ))}
    </fieldset>
  );
}

function TextoDoOutro(p: { texto: string; aoMudar: (texto: string) => void }) {
  return (
    <textarea
      aria-label="Qual o motivo?"
      placeholder="Qual o motivo?"
      required
      maxLength={500}
      rows={3}
      value={p.texto}
      onChange={(evento) => p.aoMudar(evento.target.value)}
      className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm"
    />
  );
}
