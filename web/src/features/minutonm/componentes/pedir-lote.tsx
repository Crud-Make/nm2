import { useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { usePedirLote, type ContatoAchado } from "../api/lotes";
import { CampoDeInstrucao } from "./campo-de-instrucao";
import { EscolhaDeClientes } from "./escolha-de-clientes";
import { CampoDoTitulo, EscolhaDoModelo } from "./passo-modelo";

function mensagemDoLote(erro: unknown): string {
  if (ehStatus(erro, 429)) return "Muitos lotes seguidos. Espere um minuto e peça de novo.";
  return "Não foi possível pedir o lote. Tente de novo em instantes.";
}

// mesmo pedido para vários clientes: gera o molde primeiro (spec 019, item 9)
function useLote(aoCriar: (loteId: string) => void) {
  const pedir = usePedirLote();
  const [clientes, setClientes] = useState<ContatoAchado[]>([]);
  const [titulo, setTitulo] = useState("");
  const [instrucao, setInstrucao] = useState("");
  const [modeloId, setModeloId] = useState("");
  const [chave] = useState(() => crypto.randomUUID());
  const pode = clientes.length >= 2 && titulo.trim() !== "" && !pedir.isPending;
  const enviar = () => {
    const modelo = modeloId === "" ? {} : { modeloId };
    const pedido = { titulo: titulo.trim(), instrucao, chaveIdempotencia: chave, ...modelo };
    pedir.mutate(
      { ...pedido, contatoIds: clientes.map((c) => c.id) },
      { onSuccess: (lote) => aoCriar(lote.id) },
    );
  };
  const campos = { titulo, setTitulo, instrucao, setInstrucao, modeloId, setModeloId };
  return { pedir, clientes, setClientes, pode, enviar, ...campos };
}

export function PedirLote({ aoCriar }: { aoCriar: (loteId: string) => void }) {
  const p = useLote(aoCriar);
  return (
    <form
      aria-labelledby="titulo-lote"
      className="max-w-2xl space-y-3"
      onSubmit={(evento) => {
        evento.preventDefault();
        if (p.pode) p.enviar();
      }}
    >
      <h2 id="titulo-lote" className="text-base font-semibold">
        Gerar em lote
      </h2>
      <p className="text-sm text-muted-foreground">
        A minuta do primeiro cliente sai antes. Depois que você aprova, ela vira o molde dos demais.
      </p>
      <EscolhaDeClientes escolhidos={p.clientes} aoMudar={p.setClientes} />
      <EscolhaDoModelo valor={p.modeloId} aoMudar={p.setModeloId} />
      <CampoDoTitulo valor={p.titulo} aoMudar={p.setTitulo} />
      <CampoDeInstrucao valor={p.instrucao} aoMudar={p.setInstrucao} />
      {p.clientes.length === 1 && (
        <p className="text-sm text-muted-foreground">Inclua ao menos 2 clientes.</p>
      )}
      {p.pedir.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoLote(p.pedir.error)}
        </p>
      )}
      <Button type="submit" disabled={!p.pode}>
        {p.pedir.isPending ? "Pedindo…" : "Gerar o molde"}
      </Button>
    </form>
  );
}
