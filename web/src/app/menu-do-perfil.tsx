import { useCallback, useEffect, useId, useMemo, useRef, useState, type RefObject } from "react";
import { createPortal } from "react-dom";

import type { Eu } from "@/api/tipos";

import type { Tema } from "./use-tema";

export type { Tema };

const TEMAS: { valor: Tema; rotulo: string }[] = [
  { valor: "claro", rotulo: "Claro" },
  { valor: "escuro", rotulo: "Escuro" },
  { valor: "sistema", rotulo: "Sistema" },
];

const FOCO = "focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none";

interface Props {
  usuario: Eu;
  tema: Tema;
  aoMudarTema: (tema: Tema) => void;
  aoSair: () => void;
  saindo: boolean;
}

interface Posicao {
  top: number;
  right: number;
}

function iniciais(nome: string): string {
  const partes = nome.trim().split(/\s+/);
  const primeira = partes[0]?.[0] ?? "";
  const ultima = partes.length > 1 ? (partes.at(-1)?.[0] ?? "") : "";
  return (primeira + ultima).toUpperCase();
}

// Esc e clique fora fecham; Esc devolve o foco ao gatilho
function useFecharAoSair(
  aberto: boolean,
  refs: RefObject<HTMLElement | null>[],
  fechar: (devolverFoco: boolean) => void,
) {
  useEffect(() => {
    if (!aberto) {
      return;
    }
    const aoTeclar = (evento: KeyboardEvent) => evento.key === "Escape" && fechar(true);
    const aoApontar = (evento: PointerEvent) => {
      const alvo = evento.target as Node;
      if (!refs.some((ref) => ref.current?.contains(alvo))) {
        fechar(false);
      }
    };
    document.addEventListener("keydown", aoTeclar);
    document.addEventListener("pointerdown", aoApontar);
    return () => {
      document.removeEventListener("keydown", aoTeclar);
      document.removeEventListener("pointerdown", aoApontar);
    };
  }, [aberto, refs, fechar]);
}

function ControleDeTema({ tema, aoMudarTema }: Pick<Props, "tema" | "aoMudarTema">) {
  return (
    <div className="px-3 pt-2 pb-3">
      <p className="pb-2 text-[12px] font-medium text-muted-foreground">Tema</p>
      <div
        role="group"
        aria-label="Tema"
        className="grid grid-cols-3 gap-1 rounded-lg bg-muted p-1"
      >
        {TEMAS.map(({ valor, rotulo }) => (
          <button
            key={valor}
            type="button"
            role="menuitemradio"
            aria-checked={tema === valor}
            className={`h-10 rounded-md text-[13px] font-medium transition-colors ${FOCO} ${
              tema === valor
                ? "bg-card text-foreground shadow-sm"
                : "text-muted-foreground hover:text-foreground"
            }`}
            onClick={() => aoMudarTema(valor)}
          >
            {rotulo}
          </button>
        ))}
      </div>
    </div>
  );
}

interface PropsDoPainel extends Omit<Props, "usuario"> {
  id: string;
  usuario: Eu;
  posicao: Posicao;
  refDoPainel: RefObject<HTMLDivElement | null>;
}

// no body, fora do cabeçalho: lá os tokens de cor seguem o canal, e o menu fica neutro
function Painel({ id, usuario, posicao, refDoPainel, saindo, aoSair, ...tema }: PropsDoPainel) {
  return createPortal(
    <div
      ref={refDoPainel}
      id={id}
      role="menu"
      aria-label="Perfil"
      style={posicao}
      className="fixed z-50 w-64 origin-top-right rounded-xl border bg-card text-foreground shadow-flutuante transition-[opacity,transform] duration-150 ease-saida starting:scale-95 starting:opacity-0"
    >
      <div className="px-3 pt-3 pb-2">
        <p className="truncate text-[14px] font-semibold">{usuario.nome}</p>
        <p className="truncate text-[13px] text-muted-foreground">{usuario.escritorio.nome}</p>
      </div>
      <ControleDeTema {...tema} />
      <div role="separator" className="h-px bg-border" />
      <div className="p-1">
        <button
          type="button"
          role="menuitem"
          disabled={saindo}
          className={`flex h-10 w-full items-center rounded-lg px-2 text-left text-[14px] text-texto-2 hover:bg-pairar disabled:opacity-60 ${FOCO}`}
          onClick={aoSair}
        >
          {saindo ? "Saindo…" : "Sair"}
        </button>
      </div>
    </div>,
    document.body,
  );
}

// aberto = tem posição; o painel abre 8px abaixo do gatilho, alinhado à direita dele
function useMenuAncorado() {
  const refDoGatilho = useRef<HTMLButtonElement>(null);
  const refDoPainel = useRef<HTMLDivElement>(null);
  const [posicao, setPosicao] = useState<Posicao | null>(null);
  const refs = useMemo(() => [refDoGatilho, refDoPainel], []);
  const fechar = useCallback((devolverFoco: boolean) => {
    setPosicao(null);
    if (devolverFoco) {
      refDoGatilho.current?.focus();
    }
  }, []);
  useFecharAoSair(posicao !== null, refs, fechar);
  const alternar = () => {
    const caixa = refDoGatilho.current?.getBoundingClientRect();
    setPosicao(
      posicao || !caixa ? null : { top: caixa.bottom + 8, right: innerWidth - caixa.right },
    );
  };
  return { refDoGatilho, refDoPainel, posicao, alternar };
}

export function MenuDoPerfil({ usuario, ...resto }: Props) {
  const id = useId();
  const { refDoGatilho, refDoPainel, posicao, alternar } = useMenuAncorado();
  return (
    <>
      <button
        ref={refDoGatilho}
        type="button"
        aria-label={`Perfil de ${usuario.nome}`}
        aria-haspopup="menu"
        aria-expanded={posicao !== null}
        aria-controls={posicao ? id : undefined}
        className={`grid size-10 pressionar place-items-center rounded-full ${FOCO}`}
        onClick={alternar}
      >
        <span className="grid size-8 place-items-center rounded-full bg-avatar text-[12px] font-semibold text-foreground ring-1 ring-white/40">
          {iniciais(usuario.nome)}
        </span>
      </button>
      {posicao && (
        <Painel id={id} usuario={usuario} posicao={posicao} refDoPainel={refDoPainel} {...resto} />
      )}
    </>
  );
}
