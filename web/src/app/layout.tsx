import { useRef, type ReactNode } from "react";

import type { Eu } from "@/api/tipos";

import { Cabecalho } from "./cabecalho";
import { MenuLateral } from "./menu-lateral";
import { useMenu } from "./use-menu";

export function Layout({ usuario, children }: { usuario: Eu; children: ReactNode }) {
  const menu = useMenu();
  const refDoBotao = useRef<HTMLButtonElement>(null);
  const fecharComEsc = () => {
    menu.fecharGaveta();
    refDoBotao.current?.focus();
  };
  return (
    <div className="flex h-svh flex-col">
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
