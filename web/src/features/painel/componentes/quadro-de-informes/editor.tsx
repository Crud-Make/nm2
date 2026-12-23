import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";

import type { PrioridadeDoInforme, RascunhoDeInforme } from "../../api/informes";
import { LIMITE, PRIORIDADES } from "./prioridade";

type Props = {
  id: string;
  inicial: RascunhoDeInforme;
  rotulo: string;
  rotuloEnviando: string;
  enviando: boolean;
  erro: string | null;
  aoEnviar: (rascunho: RascunhoDeInforme) => void;
  aoCancelar: () => void;
};

function EscolherPrioridade(p: {
  nome: string;
  valor: PrioridadeDoInforme;
  aoMudar: (v: PrioridadeDoInforme) => void;
}) {
  return (
    <fieldset className="quadro-escolha">
      <legend className="quadro-legenda">Prioridade</legend>
      {PRIORIDADES.map((item) => (
        <label key={item.valor} data-prioridade={item.valor} className="quadro-opcao">
          <input
            type="radio"
            name={p.nome}
            value={item.valor}
            checked={p.valor === item.valor}
            onChange={() => p.aoMudar(item.valor)}
            className="sr-only"
          />
          <span aria-hidden className="quadro-etiqueta-ponto" />
          {item.rotulo}
        </label>
      ))}
    </fieldset>
  );
}

function Rodape(p: { idContador: string; tamanho: number; bloqueado: boolean } & Props) {
  return (
    <div className="flex flex-wrap items-center justify-between gap-2">
      <span id={p.idContador} className="text-xs text-muted-foreground tabular-nums">
        {p.tamanho}/{LIMITE}
      </span>
      <div className="flex gap-2">
        <Button variante="contorno" className="h-7 px-2.5 text-xs" onClick={p.aoCancelar}>
          Cancelar
        </Button>
        <Button type="submit" className="h-7 px-2.5 text-xs" disabled={p.bloqueado}>
          {p.enviando ? p.rotuloEnviando : p.rotulo}
        </Button>
      </div>
    </div>
  );
}

// o mesmo editor serve para escrever e para alterar: texto até 500 e a etiqueta de prioridade
export function EditorDeInforme(p: Props) {
  const [texto, setTexto] = useState(p.inicial.texto);
  const [prioridade, setPrioridade] = useState(p.inicial.prioridade);
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    p.aoEnviar({ texto: texto.trim(), prioridade });
  };
  const idContador = `${p.id}-contador`;
  return (
    <form onSubmit={enviar} className="flex h-full flex-col gap-2">
      <label htmlFor={`${p.id}-texto`} className="sr-only">
        Texto do informe
      </label>
      <textarea
        id={`${p.id}-texto`}
        value={texto}
        maxLength={LIMITE}
        rows={3}
        autoFocus
        onChange={(e) => setTexto(e.target.value)}
        placeholder="Ex.: Equipe, protocolar o recurso do processo do Fernando até sexta"
        aria-invalid={p.erro !== null}
        aria-describedby={idContador}
        className="quadro-campo"
      />
      <EscolherPrioridade nome={`${p.id}-prioridade`} valor={prioridade} aoMudar={setPrioridade} />
      <Rodape
        {...p}
        idContador={idContador}
        tamanho={texto.length}
        bloqueado={texto.trim() === "" || p.enviando}
      />
      {p.erro !== null ? (
        <p role="alert" className="text-sm text-destructive">
          {p.erro}
        </p>
      ) : null}
    </form>
  );
}
