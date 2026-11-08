import { useCallback } from "react";

import { createRoute } from "@tanstack/react-router";

import { AbrirPainel, EditarLayoutDoPainel, type Aberto } from "@/features/clicknm";

import { useIrPara } from "./ir-ao-no";
import { autenticada } from "./rota-autenticada";

// abre o painel no nó dele, com ?vis=; replace troca a entrada no histórico
function useIrParaOPainel(replace: boolean) {
  const irPara = useIrPara();
  return useCallback(
    (aberto: Aberto, vis: string) => irPara(aberto, { vis }, replace),
    [irPara, replace],
  );
}

// o link do aviso painel_mencao (055-I2): acha o nó do painel e abre ele lá
const painelDoClicknm = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/paineis/$visId",
  component: function RotaDoPainel() {
    const { visId } = painelDoClicknm.useParams();
    return <AbrirPainel visId={visId} aoAchar={useIrParaOPainel(true)} />;
  },
});

// a tela cheia de editar o layout do painel (055-I2, item 57); "Sair" volta ao painel com os dados
const layoutDoPainel = createRoute({
  getParentRoute: () => autenticada,
  path: "/clicknm/paineis/$visId/layout",
  component: function RotaDoLayout() {
    const { visId } = layoutDoPainel.useParams();
    return <EditarLayoutDoPainel visId={visId} aoSair={useIrParaOPainel(false)} />;
  },
});

export const rotasDePaineis = [painelDoClicknm, layoutDoPainel] as const;
