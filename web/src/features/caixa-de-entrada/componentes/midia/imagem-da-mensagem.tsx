import { useEffect, useRef, useState } from "react";
import { createPortal } from "react-dom";

import { enderecoDaMidia } from "../../api/midia";
import { IconeBaixar, IconeFechar } from "./icones-de-midia";

interface Props {
  mensagemId: string;
  descricao: string;
  aoFalhar: () => void;
}

// miniatura que abre grande; ao fechar, o foco volta para a miniatura
export function ImagemDaMensagem({ mensagemId, descricao, aoFalhar }: Props) {
  const [aberta, setAberta] = useState(false);
  const miniatura = useRef<HTMLButtonElement>(null);
  const src = enderecoDaMidia(mensagemId);
  function fechar() {
    setAberta(false);
    miniatura.current?.focus();
  }
  return (
    <>
      <button
        ref={miniatura}
        type="button"
        aria-label="Abrir imagem em tamanho grande"
        onClick={() => setAberta(true)}
        className="block w-72 max-w-full cursor-zoom-in overflow-hidden rounded-md focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
      >
        <img
          src={src}
          alt={descricao}
          loading="lazy"
          onError={aoFalhar}
          className="max-h-80 w-full object-cover"
        />
      </button>
      {aberta && (
        <VisualizadorDeImagem
          mensagemId={mensagemId}
          descricao={descricao}
          aoFechar={fechar}
        />
      )}
    </>
  );
}

interface VisualizadorProps {
  mensagemId: string;
  descricao: string;
  aoFechar: () => void;
}

const classeDoBotao =
  "rounded-full p-2 hover:bg-white/10 focus-visible:ring-2 focus-visible:ring-white focus-visible:outline-none";

// foco no fechar ao abrir; Esc fecha de qualquer lugar da tela
function useFecharComEsc(aoFechar: () => void) {
  const botaoFechar = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    botaoFechar.current?.focus();
  }, []);
  useEffect(() => {
    function aoTeclar(evento: KeyboardEvent) {
      if (evento.key === "Escape") aoFechar();
    }
    document.addEventListener("keydown", aoTeclar);
    return () => document.removeEventListener("keydown", aoTeclar);
  }, [aoFechar]);
  return botaoFechar;
}

function VisualizadorDeImagem({
  mensagemId,
  descricao,
  aoFechar,
}: VisualizadorProps) {
  const botaoFechar = useFecharComEsc(aoFechar);
  return createPortal(
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Imagem em tamanho grande"
      className="fixed inset-0 z-50 flex flex-col bg-black/90 text-white"
      onClick={(evento) => evento.target === evento.currentTarget && aoFechar()}
    >
      <div className="flex justify-end gap-1 p-3">
        <a
          href={enderecoDaMidia(mensagemId, true)}
          aria-label="Baixar imagem"
          className={classeDoBotao}
        >
          <IconeBaixar />
        </a>
        <button
          ref={botaoFechar}
          type="button"
          aria-label="Fechar imagem"
          onClick={aoFechar}
          className={classeDoBotao}
        >
          <IconeFechar />
        </button>
      </div>
      <img
        src={enderecoDaMidia(mensagemId)}
        alt={descricao}
        className="m-auto max-h-[calc(100%-5rem)] max-w-[calc(100%-2rem)] object-contain"
      />
    </div>,
    document.body,
  );
}
