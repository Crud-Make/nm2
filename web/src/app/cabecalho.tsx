import { useNavigate } from "@tanstack/react-router";

import type { RefObject } from "react";

import type { Eu } from "@/api/tipos";
import { BotaoSair } from "@/features/login";
import { Button } from "@/ui/button";

import { IconeMenu } from "./icones";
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
    <header className="flex h-12 shrink-0 items-center gap-3 border-b bg-card px-2 text-card-foreground md:px-3">
      <Button
        ref={refDoBotao}
        variante="fantasma"
        className="size-9 px-0"
        aria-label={menuExpandido ? "Fechar menu" : "Abrir menu"}
        aria-expanded={menuExpandido}
        aria-controls={ID_DO_MENU}
        onClick={aoAlternarMenu}
      >
        <IconeMenu />
      </Button>
      <span
        aria-hidden
        className="grid size-7 place-items-center rounded-md bg-muted text-xs font-semibold"
      >
        NM
      </span>
      <span className="ml-auto hidden truncate text-sm opacity-80 sm:inline">
        {usuario.nome} · {usuario.escritorio.nome}
      </span>
      <div className="ml-auto sm:ml-0">
        <BotaoSair aoSair={() => void navegar({ to: "/login" })} />
      </div>
    </header>
  );
}
