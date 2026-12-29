import { getRouteApi, useNavigate } from "@tanstack/react-router";

import { AssistenteDoEscritorio } from "@/features/chat";
import { TelaDaControladoria } from "@/features/controladoria";

const rota = getRouteApi("/autenticada/controladoria");

export function RotaControladoria() {
  const { usuario } = rota.useRouteContext();
  const navegar = useNavigate();
  return (
    <TelaDaControladoria
      admin={usuario.papel === "admin"}
      usuarioId={usuario.id}
      caco={<AssistenteDoEscritorio />}
      aoAbrir={(id) =>
        void navegar({ to: "/controladoria/$id", params: { id } })
      }
    />
  );
}
