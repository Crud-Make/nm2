import { useEffect, useRef, useState, type ReactNode } from "react";

import { ehStatus } from "@/api/erro";

import { useApagarDocumento } from "../api/documentos";
import { useBaixarDocumento, type Formato } from "../api/exportar";
import type { DocumentoProducao } from "../api/tipos";
import { Icone, type NomeDoIcone } from "./icones";

interface Props {
  documento: DocumentoProducao;
  aoAbrir: () => void;
}

export function AcoesDoDocumento({ documento: d, aoAbrir }: Props) {
  const baixar = useBaixarDocumento();
  const apagar = useApagarDocumento();
  const formato = (f: Formato) => baixar.mutate({ id: d.id, nome: d.nome, formato: f });
  const erro = baixar.isError
    ? ehStatus(baixar.error, 503)
      ? "PDF indisponível agora; o Word continua disponível."
      : "Não foi possível baixar."
    : apagar.isError
      ? "Não foi possível excluir."
      : "";
  return (
    <div className="relative flex items-center justify-center gap-1">
      <Menu icone="baixar" rotulo={`Baixar ${d.nome}`}>
        <Item aoClicar={() => formato("docx")}>Baixar em Word</Item>
        <Item aoClicar={() => formato("pdf")}>Baixar em PDF</Item>
      </Menu>
      <MaisAcoes documento={d} aoAbrir={aoAbrir} apagar={apagar} />
      {erro !== "" && (
        <span
          role="alert"
          className="absolute top-full right-0 z-10 text-xs whitespace-nowrap text-destructive"
        >
          {erro}
        </span>
      )}
    </div>
  );
}

type Apagar = ReturnType<typeof useApagarDocumento>;

function MaisAcoes({ documento: d, aoAbrir, apagar }: Props & { apagar: Apagar }) {
  const [confirmar, setConfirmar] = useState(false);
  return (
    <Menu icone="mais" rotulo={`Mais ações de ${d.nome}`} aoFechar={() => setConfirmar(false)}>
      <Item aoClicar={aoAbrir}>Abrir</Item>
      <Item aoClicar={aoAbrir}>Editar</Item>
      {confirmar ? (
        <span className="block px-2 py-1.5 text-sm">
          Excluir este documento?
          <span className="mt-1 flex gap-2">
            <button
              type="button"
              disabled={apagar.isPending}
              onClick={() => apagar.mutate(d.id)}
              className="rounded bg-destructive px-2 py-1 text-xs text-white"
            >
              Confirmar exclusão
            </button>
            <button type="button" onClick={() => setConfirmar(false)} className="px-2 text-xs">
              Manter
            </button>
          </span>
        </span>
      ) : (
        <Item manter perigo aoClicar={() => setConfirmar(true)}>
          Excluir
        </Item>
      )}
    </Menu>
  );
}

interface MenuProps {
  icone: NomeDoIcone;
  rotulo: string;
  aoFechar?: () => void;
  children: ReactNode;
}

function Menu({ icone, rotulo, aoFechar, children }: MenuProps) {
  const [aberto, setAberto] = useState(false);
  const raiz = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!aberto) return;
    const fora = (e: MouseEvent) => {
      if (e.target instanceof Node && raiz.current?.contains(e.target)) return;
      setAberto(false);
      aoFechar?.();
    };
    document.addEventListener("mousedown", fora);
    return () => document.removeEventListener("mousedown", fora);
  }, [aberto, aoFechar]);
  return (
    <div ref={raiz} className="relative">
      <button
        type="button"
        aria-label={rotulo}
        aria-expanded={aberto}
        onClick={() => setAberto((v) => !v)}
        className="grid size-8 place-items-center rounded-md text-texto-2 hover:bg-pairar hover:text-foreground"
      >
        <Icone nome={icone} classe="size-5" />
      </button>
      {aberto && (
        <div
          role="menu"
          onClick={(e) => {
            const alvo = e.target;
            if (alvo instanceof HTMLElement && alvo.dataset.fecha === "sim") setAberto(false);
          }}
          className="absolute right-0 z-20 mt-1 w-48 rounded-lg border bg-card p-1 text-left shadow-flutuante"
        >
          {children}
        </div>
      )}
    </div>
  );
}

interface ItemProps {
  aoClicar: () => void;
  children: ReactNode;
  perigo?: boolean;
  // Excluir não fecha: o menu vira a confirmação
  manter?: boolean;
}

function Item({ aoClicar, children, perigo = false, manter = false }: ItemProps) {
  return (
    <button
      type="button"
      role="menuitem"
      data-fecha={manter ? "nao" : "sim"}
      onClick={aoClicar}
      className={`block w-full rounded px-2 py-1.5 text-left text-sm hover:bg-pairar ${perigo ? "text-destructive" : ""}`}
    >
      {children}
    </button>
  );
}
