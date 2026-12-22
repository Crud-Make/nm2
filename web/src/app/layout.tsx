import { useRef, type ReactNode } from "react";

import type { Canal, Eu } from "@/api/tipos";
import { useTempoReal } from "@/features/caixa-de-entrada";
import { useNaoLidas } from "@/features/chat";
import { AvisoDeNovidades, useNovidadesNaoVistas } from "@/features/controladoria";

import { Cabecalho } from "./cabecalho";
import { MenuLateral } from "./menu-lateral";
import { useMenu } from "./use-menu";
import { useSaida } from "./use-saida";
import { useTema } from "./use-tema";

interface Props {
  usuario: Eu;
  canal: Canal | undefined;
  children: ReactNode;
}

// número ao lado de cada item do menu, pelo id do catálogo
function useContadores(usuarioId: string) {
  const naoLidas = useNaoLidas();
  const controladoria = useNovidadesNaoVistas(usuarioId);
  return { chat: naoLidas.data ?? 0, controladoria };
}

export function Layout({ usuario, canal, children }: Props) {
  useTempoReal();
  const menu = useMenu();
  const refDoBotao = useRef<HTMLButtonElement>(null);
  const tema = useTema();
  const saida = useSaida();
  const fecharComEsc = () => {
    menu.fecharGaveta();
    refDoBotao.current?.focus();
  };
  return (
    <div className="casca-nm-one flex h-svh">
      <MenuLateral
        recolhido={menu.recolhido}
        gavetaAberta={menu.gavetaAberta}
        aoFecharGaveta={menu.fecharGaveta}
        aoFecharComEsc={fecharComEsc}
        donoPlataforma={usuario.donoPlataforma === true}
        admin={usuario.papel === "admin"}
        nome={usuario.nome}
        fotoUrl={usuario.fotoUrl}
        avatar={usuario.avatar}
        escritorio={usuario.escritorio.nome}
        tema={tema.tema}
        aoMudarTema={tema.mudar}
        aoSair={saida.sair}
        saindo={saida.saindo}
        contadores={useContadores(usuario.id)}
      />
      <div
        data-canal={canal}
        className="painel-nm-one flex min-h-0 min-w-0 flex-1 flex-col bg-background text-foreground"
      >
        <Cabecalho
          refDoBotao={refDoBotao}
          menuExpandido={menu.expandido}
          aoAlternarMenu={menu.alternar}
        />
        <div className="min-h-0 flex-1 overflow-y-auto">{children}</div>
      </div>
      <AvisoDeNovidades />
    </div>
  );
}
