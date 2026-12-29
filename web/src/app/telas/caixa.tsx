import { getRouteApi } from "@tanstack/react-router";

import { CaixaDeEntrada, type FiltrosDaCaixa } from "@/features/caixa-de-entrada";

import { faixaDaConversa } from "../juntar-propostas";

const rota = getRouteApi("/autenticada/caixa");

export function RotaCaixa() {
  const filtros = rota.useSearch();
  const { usuario } = rota.useRouteContext();
  const navegar = rota.useNavigate();
  const aoMudar = (mudanca: Partial<FiltrosDaCaixa>) =>
    void navegar({
      search: (atual) => ({ ...atual, ...mudanca, abaInvalida: undefined }),
    });
  return (
    <CaixaDeEntrada
      filtros={filtros}
      euId={usuario.id}
      euNome={usuario.nome}
      admin={usuario.papel === "admin"}
      aoMudar={aoMudar}
      faixa={faixaDaConversa}
    />
  );
}
