import { getRouteApi } from "@tanstack/react-router";

import { PaginaDeProcessos } from "../pagina-de-processos";

const rota = getRouteApi("/autenticada/processos");

export function RotaProcessos() {
  const navegar = rota.useNavigate();
  const busca = rota.useSearch();
  return (
    <PaginaDeProcessos
      busca={busca}
      aoNavegar={(search) => void navegar({ search })}
    />
  );
}
