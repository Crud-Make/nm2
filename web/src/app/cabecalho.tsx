import { useNavigate } from "@tanstack/react-router";

import type { RefObject } from "react";

import type { Eu } from "@/api/tipos";
import { BotaoSair } from "@/features/login";

import { IconePainel } from "./icones";
import { ID_DO_MENU } from "./menu-lateral";

interface Props {
  usuario: Eu;
  refDoBotao: RefObject<HTMLButtonElement | null>;
  menuExpandido: boolean;
  aoAlternarMenu: () => void;
}

export function Cabecalho({ usuario, refDoBotao, menuExpandido, aoAlternarMenu }: Props) {
  const navegar = useNavigate();
  return (
    <header className="flex h-14 shrink-0 items-center gap-3 border-b px-3 cabecalho-canal md:px-4">
      <button
        ref={refDoBotao}
        type="button"
        className="grid size-9 pressionar place-items-center rounded-lg text-muted-foreground hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none"
        aria-label={menuExpandido ? "Recolher menu" : "Abrir menu"}
        aria-expanded={menuExpandido}
        aria-controls={ID_DO_MENU}
        onClick={aoAlternarMenu}
      >
        <IconePainel aberto={menuExpandido} />
      </button>
      <span aria-hidden className="text-[15px] font-semibold tracking-tight">
        NM
      </span>
      <span className="ml-auto hidden truncate text-[13px] text-muted-foreground sm:inline">
        <span className="font-medium text-texto-2">{usuario.nome}</span> · {usuario.escritorio.nome}
      </span>
      <div className="ml-auto sm:ml-0">
        <BotaoSair aoSair={() => void navegar({ to: "/login" })} />
      </div>
    </header>
  );
}
