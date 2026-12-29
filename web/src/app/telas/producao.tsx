import { getRouteApi } from "@tanstack/react-router";

import { TelaDeProducao } from "@/features/producao-juridica";

const rota = getRouteApi("/autenticada/producao-juridica");

export function RotaProducao() {
  const origem = rota.useSearch();
  const navegar = rota.useNavigate();
  return <TelaDeProducao origem={origem} aoLimparOrigem={() => void navegar({ search: {} })} />;
}
