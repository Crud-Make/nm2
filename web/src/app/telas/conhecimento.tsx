import { getRouteApi } from "@tanstack/react-router";

import { IdentidadeDoEscritorio } from "@/features/agente";
import { AssistenteDoEscritorio } from "@/features/chat";
import { TelaDoConhecimento } from "@/features/conhecimento";

const rota = getRouteApi("/autenticada/conhecimento");

export function RotaConhecimento() {
  const { usuario } = rota.useRouteContext();
  return (
    <TelaDoConhecimento
      admin={usuario.papel === "admin"}
      ensinar={
        <div className="h-[calc(100dvh-3.5rem-2rem)] overflow-hidden rounded-lg border">
          <AssistenteDoEscritorio />
        </div>
      }
      identidade={<IdentidadeDoEscritorio admin={usuario.papel === "admin"} />}
    />
  );
}
