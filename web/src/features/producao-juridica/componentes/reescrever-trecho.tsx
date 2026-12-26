import { useState } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { motivoDoCaco, useReescreverTrecho } from "../api/caco";

export interface Selecao {
  inicio: number;
  fim: number;
}

interface Props {
  id: string;
  conteudo: string;
  selecao: Selecao;
  aoTrocar: (novo: string) => void;
  aoFechar: () => void;
}

// spec 090, item 3: o Caco propõe; só o Aceitar troca o trecho no texto
export function ReescreverTrecho({ id, conteudo, selecao, aoTrocar, aoFechar }: Props) {
  const trecho = conteudo.slice(selecao.inicio, selecao.fim);
  const reescrever = useReescreverTrecho(id);
  const aceitar = (texto: string) => {
    aoTrocar(conteudo.slice(0, selecao.inicio) + texto + conteudo.slice(selecao.fim));
    aoFechar();
  };
  return (
    <section
      aria-label="Reescrever com o Caco"
      className="space-y-3 rounded-lg border p-3 print:hidden"
    >
      <p className="line-clamp-3 border-l-2 pl-2 text-xs whitespace-pre-wrap text-muted-foreground">
        {trecho}
      </p>
      <Instrucao
        pendente={reescrever.isPending}
        aoPedir={(instrucao) => reescrever.mutate({ trecho, instrucao })}
      />
      {reescrever.isError && (
        <p role="alert" className="text-sm text-destructive">
          {motivoDoCaco(reescrever.error)}
        </p>
      )}
      {reescrever.isSuccess && (
        <Proposta texto={reescrever.data} aoAceitar={aceitar} aoDescartar={aoFechar} />
      )}
    </section>
  );
}

interface PropostaProps {
  texto: string;
  aoAceitar: (texto: string) => void;
  aoDescartar: () => void;
}

function Proposta({ texto, aoAceitar, aoDescartar }: PropostaProps) {
  return (
    <div className="space-y-2">
      <p className="rounded-md bg-muted p-2 text-sm whitespace-pre-wrap">{texto}</p>
      <div className="flex gap-2">
        <Button className="h-8" onClick={() => aoAceitar(texto)}>
          Aceitar
        </Button>
        <Button variante="contorno" className="h-8" onClick={aoDescartar}>
          Descartar
        </Button>
      </div>
    </div>
  );
}

function Instrucao({ pendente, aoPedir }: { pendente: boolean; aoPedir: (i: string) => void }) {
  const [instrucao, setInstrucao] = useState("");
  return (
    <form
      className="flex gap-2"
      onSubmit={(e) => {
        e.preventDefault();
        if (instrucao.trim() !== "") aoPedir(instrucao.trim());
      }}
    >
      <Input
        aria-label="Instrução para o Caco"
        placeholder="Ex.: deixe mais formal e objetivo"
        value={instrucao}
        onChange={(e) => setInstrucao(e.target.value)}
        className="h-8"
      />
      <Button type="submit" className="h-8" disabled={pendente}>
        {pendente ? "Reescrevendo…" : "Pedir ao Caco"}
      </Button>
    </form>
  );
}
