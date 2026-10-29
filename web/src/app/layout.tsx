import { useRef, type ReactNode } from "react";

import type { Canal, Eu } from "@/api/tipos";

import { Cabecalho } from "./cabecalho";
import { MenuLateral } from "./menu-lateral";
import { useSaida } from "./use-saida";
import { useMenu } from "./use-menu";
import { useTema } from "./use-tema";

interface Props {
  usuario: Eu;
  canal: Canal | undefined;
  children: ReactNode;
}

// data-canal redefine os tokens de cor (estilos.css) para a área logada inteira
export function Layout({ usuario, canal, children }: Props) {
  const menu = useMenu();
  const refDoBotao = useRef<HTMLButtonElement>(null);
  const tema = useTema();
  const saida = useSaida();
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
        tema={tema.tema}
        aoMudarTema={tema.mudar}
      />
      <div className="flex min-h-0 flex-1">
        <MenuLateral
          recolhido={menu.recolhido}
          gavetaAberta={menu.gavetaAberta}
          aoFecharGaveta={menu.fecharGaveta}
          aoFecharComEsc={fecharComEsc}
          aoAlternar={menu.alternar}
          donoPlataforma={usuario.donoPlataforma === true}
          aoSair={saida.sair}
          saindo={saida.saindo}
        />
        <div className="min-w-0 flex-1">{children}</div>
      </div>
    </div>
  );
}
