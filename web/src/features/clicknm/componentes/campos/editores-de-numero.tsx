import { useState } from "react";

import { ErroPerto } from "../erro-perto";
import { ESTILO_DA_ENTRADA, type EditorProps } from "./tipos";
import {
  arredondar,
  centavosDe,
  comoNumero,
  formatarMoeda,
  formatarNumero,
  lerNumeroBr,
} from "./valores";

interface NumeroProps {
  rotulo: string;
  atual: number | undefined;
  inicial: string;
  ler: (texto: string) => number | undefined;
  aviso: string;
  aoGravar: (valor: number | null) => void;
}

// grava ao sair; vazio limpa; texto que não é número mostra o aviso e não grava
function NumeroAoSair(p: NumeroProps) {
  const [texto, setTexto] = useState(p.inicial);
  const [invalido, setInvalido] = useState(false);
  const gravar = () => {
    if (texto.trim() === "") return p.atual !== undefined && p.aoGravar(null);
    const n = p.ler(texto);
    setInvalido(n === undefined);
    if (n !== undefined && n !== p.atual) p.aoGravar(n);
  };
  return (
    <div className="flex flex-col gap-1">
      <input
        aria-label={p.rotulo}
        inputMode="decimal"
        value={texto}
        placeholder="—"
        onChange={(e) => setTexto(e.target.value)}
        onBlur={gravar}
        className={`${ESTILO_DA_ENTRADA} text-right tabular-nums`}
      />
      <ErroPerto texto={invalido ? p.aviso : undefined} />
    </div>
  );
}

export function EditorNumero({ campo, valor, aoGravar }: EditorProps) {
  const casas = campo.config.casas ?? 0;
  const atual = comoNumero(valor);
  const ler = (t: string) => {
    const n = lerNumeroBr(t);
    return n === undefined ? undefined : arredondar(n, casas);
  };
  return (
    <NumeroAoSair
      rotulo={campo.nome}
      atual={atual}
      inicial={atual === undefined ? "" : formatarNumero(atual, casas)}
      ler={ler}
      aviso={casas === 0 ? "Escreva um número, como 1.234." : "Escreva um número, como 1.234,5."}
      aoGravar={aoGravar}
    />
  );
}

export function EditorMoeda({ campo, valor, aoGravar }: EditorProps) {
  const atual = comoNumero(valor);
  return (
    <NumeroAoSair
      rotulo={campo.nome}
      atual={atual}
      inicial={atual === undefined ? "" : formatarMoeda(atual, campo.config.moeda ?? "BRL")}
      ler={centavosDe}
      aviso="Escreva o valor, como 1.234,56."
      aoGravar={aoGravar}
    />
  );
}

export function EditorProgressoManual({ campo, valor, aoGravar }: EditorProps) {
  const atual = comoNumero(valor);
  const ler = (t: string) => {
    const n = lerNumeroBr(t.replace("%", ""));
    return n !== undefined && Number.isInteger(n) && n >= 0 && n <= 100 ? n : undefined;
  };
  return (
    <div className="flex items-start gap-3">
      <div className="w-24 shrink-0">
        <NumeroAoSair
          rotulo={campo.nome}
          atual={atual}
          inicial={atual === undefined ? "" : String(atual)}
          ler={ler}
          aviso="De 0 a 100."
          aoGravar={aoGravar}
        />
      </div>
      <BarraDeProgresso valor={atual ?? 0} />
    </div>
  );
}

export function BarraDeProgresso({ valor }: { valor: number }) {
  const cheio = Math.min(100, Math.max(0, valor));
  return (
    <div className="flex min-h-8 flex-1 items-center gap-2">
      <div aria-hidden className="h-1.5 flex-1 rounded-full bg-muted">
        <div
          className="h-full rounded-full bg-canal-acento" // unslop-ignore: barra de progresso fina, ponta redonda
          style={{ width: `${cheio}%` }}
        />
      </div>
      <span className="w-10 text-right text-[13px] tabular-nums">{cheio}%</span>
    </div>
  );
}

function Estrela({ cheia }: { cheia: boolean }) {
  return (
    <svg aria-hidden viewBox="0 0 24 24" className="size-4" fill={cheia ? "currentColor" : "none"}>
      <path
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinejoin="round"
        d="m12 3 2.8 5.7 6.2.9-4.5 4.4 1.1 6.2L12 17.3 6.4 20.2l1.1-6.2L3 9.6l6.2-.9z"
      />
    </svg>
  );
}

// clicar na nota atual tira a nota
export function EditorAvaliacao({ campo, valor, aoGravar }: EditorProps) {
  const maximo = campo.config.maximo ?? 5;
  const atual = comoNumero(valor) ?? 0;
  const notas = Array.from({ length: maximo }, (_, i) => i + 1);
  return (
    <div role="group" aria-label={campo.nome} className="flex min-h-8 items-center gap-0.5">
      {notas.map((n) => (
        <button
          key={n}
          type="button"
          aria-label={`${n} de ${maximo}`}
          aria-pressed={n === atual}
          onClick={() => aoGravar(n === atual ? null : n)}
          className={n <= atual ? "p-0.5 text-foreground" : "p-0.5 text-texto-4 hover:text-texto-2"}
        >
          <Estrela cheia={n <= atual} />
        </button>
      ))}
    </div>
  );
}
