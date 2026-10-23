import { useRef, type ReactNode } from "react";

import type { Canal, Eu } from "@/api/tipos";

import { Cabecalho } from "./cabecalho";
import { MenuLateral } from "./menu-lateral";
import { useMenu } from "./use-menu";

interface Props {
  usuario: Eu;
  canal: Canal | undefined;
  children: ReactNode;
}

// data-canal redefine os tokens de cor (estilos.css) para a área logada inteira
export function Layout({ usuario, canal, children }: Props) {
  const menu = useMenu();
  const refDoBotao = useRef<HTMLButtonElement>(null);
  const fecharComEsc = () => {
    menu.fecharGaveta();
    refDoBotao.current?.focus();
  };
  return (
    <div data-canal={canal} className="flex h-svh flex-col bg-background text-foreground">
      <Cabecalho
        usuario={usuario}
        refDoBotao={refDoBotao}
        menuExpandido={menu.expandido}
        aoAlternarMenu={menu.alternar}
      />
      <div className="flex min-h-0 flex-1">
        <MenuLateral
          recolhido={menu.recolhido}
          gavetaAberta={menu.gavetaAberta}
          aoFecharGaveta={menu.fecharGaveta}
          aoFecharComEsc={fecharComEsc}
        />
        <div className="min-w-0 flex-1">{children}</div>
      </div>
    </div>
  );
}
