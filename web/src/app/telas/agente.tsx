import { getRouteApi } from "@tanstack/react-router";

import { TelaDoAgente, type BuscaDoAgente } from "@/features/agente";

const rota = getRouteApi("/autenticada/agente");

export function RotaAgente() {
  const { usuario } = rota.useRouteContext();
  const busca = rota.useSearch();
  const navegar = rota.useNavigate();
  const aoMudar = (mudanca: Partial<BuscaDoAgente>) =>
    void navegar({ search: (atual) => ({ ...atual, ...mudanca }) });
  const admin = usuario.papel === "admin";
  return (
    <TelaDoAgente
      admin={admin}
      busca={busca}
      aoMudar={aoMudar}
      // os materiais leem o acervo, que a API só abre a gestor e admin (x-papel: gestor)
      travar={
        usuario.papel === "atendente"
          ? () => <p className="text-sm text-muted-foreground">Materiais: disponível para gestores.</p>
          : undefined
      }
    />
  );
}
