import { useNavigate } from "@tanstack/react-router";

import type { RefObject } from "react";

import type { Eu } from "@/api/tipos";
import { Sino } from "@/features/avisos";
import { useSair } from "@/features/login";

import { IconePainel } from "./icones";
import { ID_DO_MENU } from "./menu-lateral";
import { MenuDoPerfil, type Tema } from "./menu-do-perfil";

interface Props {
  usuario: Eu;
  refDoBotao: RefObject<HTMLButtonElement | null>;
  menuExpandido: boolean;
  aoAlternarMenu: () => void;
  tema: Tema;
  aoMudarTema: (tema: Tema) => void;
}

export function Cabecalho({ usuario, refDoBotao, menuExpandido, aoAlternarMenu, ...tema }: Props) {
  const navegar = useNavigate();
  const saida = useSair();
  const sair = () => saida.mutate(undefined, { onSuccess: () => void navegar({ to: "/login" }) });
  // no desktop o botão de recolher fica dentro do menu lateral; aqui só abre a gaveta do celular
  return (
    <header className="flex h-14 shrink-0 items-center gap-3 border-b px-3 cabecalho-canal md:px-4">
      <button
        ref={refDoBotao}
        type="button"
        className="grid size-9 pressionar place-items-center rounded-lg text-muted-foreground hover:bg-pairar hover:text-foreground focus-visible:ring-2 focus-visible:ring-ring focus-visible:outline-none md:hidden"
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
      <div className="ml-auto flex items-center gap-1">
        <Sino aoAbrir={() => void navegar({ to: "/avisos" })} />
        <MenuDoPerfil usuario={usuario} aoSair={sair} saindo={saida.isPending} {...tema} />
      </div>
    </header>
  );
}
