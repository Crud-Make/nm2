import { useState, type KeyboardEvent, type RefObject } from "react";

import { useEquipe } from "../api/chat";
import {
  consultaDoArroba,
  inserirMencao,
  opcoesDoArroba,
  type OpcaoDeMencao,
} from "../mencao";

// Estado da lista do @ (spec 074, item 9): abre ao digitar "@", setas andam, Enter ou Tab escolhem, Esc fecha.
// A lista é a equipe do escritório (na pasta, todos participam); o servidor só marca quem está na conversa.
export function useMencao(
  campo: RefObject<HTMLTextAreaElement | null>,
  texto: string,
  escrever: (t: string) => void,
  euId: string | undefined,
) {
  const equipe = useEquipe();
  const [cursor, setCursor] = useState(0);
  const [ativa, setAtiva] = useState(0);
  const [fechada, setFechada] = useState<number>();
  const consulta = consultaDoArroba(texto, cursor);
  const aberta = consulta !== undefined && fechada !== consulta.inicio;
  const opcoes = aberta
    ? opcoesDoArroba(equipe.data ?? [], consulta.termo, euId ?? "")
    : [];
  const indice = Math.min(ativa, Math.max(opcoes.length - 1, 0));

  function escolher(o: OpcaoDeMencao) {
    if (!consulta) return;
    const novo = inserirMencao(texto, consulta.inicio, cursor, o);
    escrever(novo.texto);
    setCursor(novo.cursor);
    setAtiva(0);
    requestAnimationFrame(() =>
      campo.current?.setSelectionRange(novo.cursor, novo.cursor),
    );
  }
  // true quando a tecla foi da lista (o composer não envia)
  function teclar(e: KeyboardEvent<HTMLTextAreaElement>): boolean {
    if (opcoes.length === 0) return false;
    const passo = { ArrowDown: 1, ArrowUp: -1 }[e.key];
    if (passo !== undefined)
      setAtiva((indice + passo + opcoes.length) % opcoes.length);
    else if ((e.key === "Enter" || e.key === "Tab") && opcoes[indice])
      escolher(opcoes[indice]);
    else if (e.key === "Escape") setFechada(consulta?.inicio);
    else return false;
    e.preventDefault();
    return true;
  }
  const mover = (posicao: number) => {
    setCursor(posicao);
    setAtiva(0);
  };
  return { opcoes, indice, escolher, teclar, mover };
}

export const idDaOpcao = (o: OpcaoDeMencao) => `mencao-${o.id}`;

export function ListaDeMencao(p: {
  opcoes: OpcaoDeMencao[];
  indice: number;
  aoEscolher: (o: OpcaoDeMencao) => void;
}) {
  if (p.opcoes.length === 0) return null;
  return (
    <ul
      id="lista-de-mencao"
      role="listbox"
      aria-label="Marcar alguém"
      className="absolute bottom-full left-0 mb-1 max-h-56 w-64 overflow-y-auto rounded-md border bg-popover p-1 text-sm shadow-md"
    >
      {p.opcoes.map((o, i) => (
        <li
          key={o.id}
          id={idDaOpcao(o)}
          role="option"
          aria-selected={i === p.indice}
          className={`cursor-pointer truncate rounded px-2 py-1 ${i === p.indice ? "bg-accent text-accent-foreground" : ""}`}
          onMouseDown={(e) => {
            e.preventDefault();
            p.aoEscolher(o);
          }}
        >
          @{o.marca}{" "}
          <span className="text-xs text-muted-foreground">{o.rotulo}</span>
        </li>
      ))}
    </ul>
  );
}
