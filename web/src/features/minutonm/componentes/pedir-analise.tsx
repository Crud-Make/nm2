import { useState } from "react";

import { Button } from "@/ui/button";

import { usePedirLote, type ContatoAchado } from "../api/lotes";
import { CampoDeInstrucao } from "./campo-de-instrucao";
import { ColunasDaAnalise } from "./colunas-da-analise";
import { EscolhaDeClientes } from "./escolha-de-clientes";
import { mensagemDoErroDoLote } from "./erro-do-lote";
import { CampoDoTitulo } from "./passo-modelo";

// uma Análise por cliente, cada uma respondendo as mesmas colunas (spec 056, item 26)
function useAnalise(aoCriar: (loteId: string) => void) {
  const pedir = usePedirLote();
  const [clientes, setClientes] = useState<ContatoAchado[]>([]);
  const [colunas, setColunas] = useState<string[]>([]);
  const [titulo, setTitulo] = useState("");
  const [instrucao, setInstrucao] = useState("");
  const [chave] = useState(() => crypto.randomUUID());
  const pode =
    clientes.length >= 2 &&
    colunas.length >= 1 &&
    titulo.trim() !== "" &&
    instrucao.trim() !== "" &&
    !pedir.isPending;
  const enviar = () =>
    pedir.mutate(
      {
        tipo: "analise",
        titulo: titulo.trim(),
        instrucao: instrucao.trim(),
        colunas,
        contatoIds: clientes.map((c) => c.id),
        chaveIdempotencia: chave,
      },
      { onSuccess: (lote) => aoCriar(lote.id) },
    );
  const campos = { clientes, setClientes, colunas, setColunas };
  return {
    pedir,
    pode,
    enviar,
    titulo,
    setTitulo,
    instrucao,
    setInstrucao,
    ...campos,
  };
}

export function PedirAnalise({
  aoCriar,
}: {
  aoCriar: (loteId: string) => void;
}) {
  const p = useAnalise(aoCriar);
  return (
    <form
      aria-label="Análise em lote"
      className="max-w-2xl space-y-3"
      onSubmit={(evento) => {
        evento.preventDefault();
        if (p.pode) p.enviar();
      }}
    >
      <p className="text-sm text-muted-foreground">
        Cada cliente ganha uma Análise dos documentos do processo dele, e as
        respostas das colunas formam uma tabela que você baixa em planilha.
      </p>
      <EscolhaDeClientes
        escolhidos={p.clientes}
        aoMudar={p.setClientes}
        comMolde={false}
      />
      <ColunasDaAnalise colunas={p.colunas} aoMudar={p.setColunas} />
      <CampoDoTitulo valor={p.titulo} aoMudar={p.setTitulo} />
      <CampoDeInstrucao valor={p.instrucao} aoMudar={p.setInstrucao} />
      {p.clientes.length === 1 && (
        <p className="text-sm text-muted-foreground">
          Inclua ao menos 2 clientes.
        </p>
      )}
      {p.pedir.isError && (
        <p role="alert" className="text-sm text-destructive">
          {mensagemDoErroDoLote(
            p.pedir.error,
            "Não foi possível pedir a análise. Tente de novo.",
            {
              422: "Confira os clientes (2 a 50), as colunas (até 10, sem repetir) e a instrução.",
              404: "Algum dos clientes não foi encontrado. Tire-o da lista e peça de novo.",
            },
          )}
        </p>
      )}
      <Button type="submit" disabled={!p.pode}>
        {p.pedir.isPending ? "Pedindo…" : "Gerar as análises"}
      </Button>
    </form>
  );
}
